package asm

import (
	"fmt"
	"strconv"
)

func encodeLd(ops []string) ([]byte, error) {
	if len(ops) != 2 {
		return nil, fmt.Errorf("ld needs 2 operands, got %d", len(ops))
	}
	k1, k2 := classify(ops[0]), classify(ops[1])

	switch {
	case k1 == Reg8 && k2 == Imm:
		v, err := strconv.ParseUint(ops[1], 0, 8)
		if err != nil {
			return nil, fmt.Errorf("ld %s: bad 8-bit value %q: %w", ops[0], ops[1], err)
		}
		return []byte{0x10 + regID[ops[0]], byte(v)}, nil
	case k1 == k2 && (k1 == Reg8 || k1 == Reg16):
		return []byte{0x1E, specByte(ops[1], ops[0])}, nil
	case k1 == Reg16 && k2 == Imm:
		v, err := strconv.ParseUint(ops[1], 0, 16)
		if err != nil {
			return nil, fmt.Errorf("ld %s: bad 16-bit value %q: %w", ops[0], ops[1], err)
		}
		return []byte{0x10 + regID[ops[0]], byte(v), byte(v >> 8)}, nil
	case k1 == Reg8 && k2 == Indirect:
		reg, _, err := memOperand(ops[1])
		if err != nil {
			return nil, err
		}
		return []byte{0x1D, specByte(reg, ops[0])}, nil
	case k1 == Reg8 && k2 == Indexed:
		reg, off, err := memOperand(ops[1])
		if err != nil {
			return nil, err
		}
		return []byte{0x1F, specByte(reg, ops[0]), off}, nil
	case k1 == Indexed && k2 == Reg8:
		reg, off, err := memOperand(ops[0])
		if err != nil {
			return nil, err
		}
		return []byte{0x2F, specByte(ops[1], reg), off}, nil
	case k1 == Indirect && k2 == Reg8:
		reg, _, err := memOperand(ops[0])
		if err != nil {
			return nil, err
		}
		return []byte{0x28, specByte(ops[1], reg)}, nil
	case k1 == Imm && k2 == Reg8:
		v, err := strconv.ParseUint(ops[0], 0, 16)
		if err != nil {
			return nil, fmt.Errorf("ld: bad address %q: %w", ops[0], err)
		}
		return []byte{0x20 + regID[ops[1]], byte(v), byte(v >> 8)}, nil
	case k1 == Indirect && k2 == Imm:
		reg, _, err := memOperand(ops[0])
		if err != nil {
			return nil, err
		}
		v, err := strconv.ParseUint(ops[1], 0, 8)
		if err != nil {
			return nil, fmt.Errorf("ld %s: bad 8-bit value %q: %w", ops[0], ops[1], err)
		}
		return []byte{0x29, regID[reg], byte(v)}, nil
	}
	return nil, fmt.Errorf("unsupported ld operands %q", ops)
}
