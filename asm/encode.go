package asm

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jgrecu/go-r8/isa"
)

// encode turns one instruction line into machine code. addr is where
// the instruction will sit; labels and final are as in assemble.
func encode(l sourceLine, addr int, labels map[string]int, final bool) ([]byte, error) {
	forms := isa.Forms(l.Mnemonic)
	if forms == nil {
		return nil, fmt.Errorf("%w %q", ErrUnknownMnemonic, l.Mnemonic)
	}
	d := match(forms, l.Operands)
	if d == nil {
		return nil, fmt.Errorf("%s: unsupported operands %q", l.Mnemonic, l.Operands)
	}
	args, err := toArgs(d, l.Operands, addr+d.Size(), labels, final)
	if err != nil {
		return nil, err
	}
	return isa.Encode(isa.Inst{Def: d, Args: args})
}

// match returns the first form whose operands the source text fits, or
// nil. The table has at most one fit for any text: the exhaustive
// reassembly test in roundtrip_test.go would fail otherwise.
func match(forms []*isa.Def, ops []string) *isa.Def {
	for _, d := range forms {
		if fitsAll(d.Args(), ops) {
			return d
		}
	}
	return nil
}

// fitsAll reports whether each operand text fits its kind, in order.
func fitsAll(kinds []isa.Kind, ops []string) bool {
	if len(kinds) != len(ops) {
		return false
	}
	for i, k := range kinds {
		if !fits(k, ops[i]) {
			return false
		}
	}
	return true
}

// fits reports whether operand text op has the shape kind k is written
// in. Labels fit a branch offset and any 16-bit value (manual p. 56).
func fits(k isa.Kind, op string) bool {
	got := classify(op)
	switch k {
	case isa.R8:
		return got == shapeReg8
	case isa.R16:
		return got == shapeReg16
	case isa.Pair:
		r, ok := isa.ParseReg(op)
		return ok && r.IsPair() // ab–gh; sp doesn't fit
	case isa.Ind:
		return got == shapeIndirect
	case isa.Idx:
		return got == shapeIndexed
	case isa.Abs:
		return got == shapeAbsolute
	case isa.Imm8, isa.Trap:
		return got == shapeImm
	case isa.Imm16, isa.Addr16, isa.Rel8:
		return got == shapeImm || isLabel(op)
	}
	return false
}

// isLabel reports whether op can only be a label reference. Register
// names are never labels: "a" is always the register (our choice; the
// manual is silent), but "A" can be a label.
func isLabel(op string) bool {
	return op != "" && classify(op) == shapeInvalid
}

// toArgs converts d's operand text into values. next is the address of
// the instruction after this one, where branch offsets count from.
func toArgs(d *isa.Def, ops []string, next int, labels map[string]int, final bool) ([]isa.Arg, error) {
	args := make([]isa.Arg, len(ops))
	for i, k := range d.Args() {
		op := ops[i]
		a := isa.Arg{Kind: k}
		switch k {
		case isa.R8, isa.R16, isa.Pair:
			a.Reg, _ = isa.ParseReg(op) // fits checked it is a register
		case isa.Ind, isa.Idx:
			reg, off, err := memOperand(op)
			if err != nil {
				return nil, err
			}
			a.Reg, _ = isa.ParseReg(reg) // memOperand checked it is a pair or sp
			a.Val = uint16(off)
		case isa.Abs:
			inside := strings.TrimSuffix(strings.TrimPrefix(op, "("), ")") // "(0xC000)" → "0xC000"
			v, err := number(d.Mnemonic(), inside, 16)
			if err != nil {
				return nil, err
			}
			a.Val = v
		case isa.Imm8, isa.Trap:
			v, err := number(d.Mnemonic(), op, 8)
			if err != nil {
				return nil, err
			}
			a.Val = v
		case isa.Imm16, isa.Addr16, isa.Rel8:
			v, err := valueOrLabel(d.Mnemonic(), op, k, next, labels, final)
			if err != nil {
				return nil, err
			}
			a.Val = v
		}
		args[i] = a
	}
	return args, nil
}

// valueOrLabel reads a number or a label reference for kind k.
func valueOrLabel(mn, op string, k isa.Kind, next int, labels map[string]int, final bool) (uint16, error) {
	if isLabel(op) {
		return labelValue(op, k, next, labels, final)
	}
	bits := 16
	if k == isa.Rel8 {
		bits = 8 // a raw branch offset byte
	}
	return number(mn, op, bits)
}

// labelValue returns what a reference to label encodes as for kind k:
// the label's address for a 16-bit operand, or for a branch (Rel8) its
// signed offset from next. In pass 1 an undefined label gives 0, a
// placeholder: an instruction's size doesn't depend on its values.
func labelValue(label string, k isa.Kind, next int, labels map[string]int, final bool) (uint16, error) {
	target, ok := labels[label]
	if !ok {
		if final {
			return 0, fmt.Errorf("undefined label %s", label) // manual p. 56
		}
		return 0, nil
	}
	if k != isa.Rel8 {
		return uint16(target), nil
	}
	dist := target - next
	if dist < -128 || dist > 127 {
		return 0, fmt.Errorf("displacement out of range: 0x%04X", uint16(dist)) // manual p. 56
	}
	return uint16(byte(int8(dist))), nil
}

// number parses a 0x-prefixed literal that must fit in bits.
func number(mn, s string, bits int) (uint16, error) {
	v, err := strconv.ParseUint(s, 0, bits)
	if err != nil {
		return 0, fmt.Errorf("%s: bad %d-bit value %q: %w", mn, bits, s, err)
	}
	return uint16(v), nil
}
