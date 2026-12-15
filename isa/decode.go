package isa

import (
	"errors"
	"fmt"
)

// Decode errors. Each one is wrapped with the details, so check for them
// with errors.Is.
var (
	ErrUnknownOpcode = errors.New("unknown opcode")  // "unknown opcode 0x02"
	ErrTruncated     = errors.New("truncated")       // "ld: truncated: need 3 bytes, have 2"
	ErrIllegal       = errors.New("illegal operand") // "ld: illegal operand 0x90" (mixed sizes, bad register, trap > 0x3F)
)

// maxTrap is the highest trap code (manual p. 44); a higher one is illegal.
const maxTrap = 0x3F

// Decode reads one instruction from the front of b and returns it and
// its size in bytes. Bytes after the instruction are ignored. On error
// it returns a zero Inst and size 0.
func Decode(b []byte) (Inst, int, error) {
	if len(b) == 0 {
		return Inst{}, 0, fmt.Errorf("%w: need 1 byte, have 0", ErrTruncated)
	}
	forms := byOp[b[0]]
	if len(forms) == 0 {
		return Inst{}, 0, fmt.Errorf("%w 0x%02X", ErrUnknownOpcode, b[0])
	}

	// Forms that share an opcode share a size and mnemonic (TestSize,
	// TestFormsPerOpcode), so the first one speaks for all of them.
	first := forms[0]
	size := first.Size()
	if len(b) < size {
		return Inst{}, 0, fmt.Errorf("%s: %w: need %d bytes, have %d", first.mnemonic, ErrTruncated, size, len(b))
	}
	for _, d := range forms {
		if args, ok := decodeArgs(d, b[:size]); ok {
			return Inst{Def: d, Args: args}, size, nil
		}
	}
	// Only forms with a specifier, register or trap-code byte can reject
	// their operands, and that byte always follows the opcode.
	return Inst{}, 0, fmt.Errorf("%s: %w 0x%02X", first.mnemonic, ErrIllegal, b[1])
}

// decodeArgs reads d's operands from b, which holds exactly d.Size()
// bytes. It reports false if a register or value is not one its kind
// allows.
func decodeArgs(d *Def, b []byte) ([]Arg, bool) {
	regs, pos := regIDs(d, b) // register IDs in operand order; pos: next unread byte
	args := make([]Arg, len(d.args))
	for i, k := range d.args {
		a := Arg{Kind: k}
		switch k {
		case R8, R16, Pair, Ind, Idx:
			a.Reg, regs = regs[0], regs[1:]
			if !regFits(k, a.Reg) {
				return nil, false
			}
			if k == Idx {
				a.Val = uint16(b[pos]) // unsigned offset
				pos++
			}
		case Imm8, Rel8, Trap:
			a.Val = uint16(b[pos])
			pos++
			if k == Trap && a.Val > maxTrap {
				return nil, false
			}
		case Imm16, Addr16, Abs:
			a.Val = uint16(b[pos]) | uint16(b[pos+1])<<8 // low byte first
			pos += 2
		}
		args[i] = a
	}
	return args, true
}

// regIDs returns the register IDs that d's encoding carries, in operand
// order, and the index of the first byte after them.
func regIDs(d *Def, b []byte) ([]Reg, int) {
	switch d.enc {
	case OpReg:
		return []Reg{Reg(b[0] - d.op)}, 1
	case SpecByte:
		return []Reg{Reg(b[1] & 0x0F), Reg(b[1] >> 4)}, 2 // first operand low nibble
	case RegByte:
		return []Reg{Reg(b[1])}, 2 // the whole byte
	}
	return nil, 1
}

// regFits reports whether r is a register kind k accepts: a–h for R8,
// and a pair or sp for R16 and for the pointer in Ind and Idx.
func regFits(k Kind, r Reg) bool {
	if k == Pair {
		return r.IsPair() // ab–gh, never sp
	}
	if k == R8 {
		return r.Is8()
	}
	return r.Is16()
}
