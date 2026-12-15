package isa

import (
	"fmt"
	"slices"
)

// Forms returns the instruction forms for mnemonic, in table order, or
// nil if there are none. The slice is the caller's own, but the forms
// are the table's, the same ones Decode returns: don't modify them.
func Forms(mnemonic string) []*Def {
	return slices.Clone(byMnemonic[mnemonic]) // Clone(nil) is nil
}

// Encode lays out in as machine code, the inverse of Decode. It reports
// ErrIllegal if in.Def is not one of the table's forms, or if the
// operands don't fit it: the wrong count or kind, a register the kind
// doesn't allow, or a value out of range.
func Encode(in Inst) ([]byte, error) {
	d := in.Def
	if !inTable(d) {
		return nil, fmt.Errorf("%w: not a form from the table", ErrIllegal)
	}
	if len(in.Args) != len(d.args) {
		return nil, fmt.Errorf("%s: %w: %d operands, want %d", d.mnemonic, ErrIllegal, len(in.Args), len(d.args))
	}

	var regs []Reg  // register IDs, in operand order
	var vals []byte // value bytes, in operand order
	for i, a := range in.Args {
		k := d.args[i]
		if a.Kind != k {
			return nil, fmt.Errorf("%s: %w: operand %d has kind %d, want %d", d.mnemonic, ErrIllegal, i+1, a.Kind, k)
		}
		switch k {
		case R8, R16, Pair, Ind, Idx:
			if !regFits(k, a.Reg) {
				return nil, fmt.Errorf("%s: %w %s", d.mnemonic, ErrIllegal, a.Reg)
			}
			regs = append(regs, a.Reg)
			if k != Idx {
				continue // Idx goes on to its offset byte
			}
		}
		if a.Val > maxVal(k) {
			return nil, fmt.Errorf("%s: %w 0x%02X", d.mnemonic, ErrIllegal, a.Val)
		}
		switch k {
		case Idx, Imm8, Rel8, Trap:
			vals = append(vals, byte(a.Val))
		case Imm16, Addr16, Abs:
			vals = append(vals, byte(a.Val), byte(a.Val>>8)) // low byte first
		}
	}

	out := make([]byte, 0, d.Size())
	switch d.enc {
	case Implied:
		out = append(out, d.op)
	case OpReg:
		out = append(out, d.op+byte(regs[0]))
	case SpecByte:
		out = append(out, d.op, byte(regs[1])<<4|byte(regs[0])) // first operand low nibble
	case RegByte:
		out = append(out, d.op, byte(regs[0])) // the whole byte
	}
	return append(out, vals...), nil
}

// inTable reports whether d is one of the table's own forms, not nil, a
// zero Def or a copy made outside the package.
func inTable(d *Def) bool {
	if d == nil {
		return false
	}
	return slices.Contains(byMnemonic[d.mnemonic], d) // pointer identity
}

// maxVal is the largest value an operand of kind k holds.
func maxVal(k Kind) uint16 {
	switch k {
	case Imm8, Rel8, Idx:
		return 0xFF
	case Trap:
		return maxTrap
	}
	return 0xFFFF
}
