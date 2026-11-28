package asm

import (
	"fmt"
	"strconv"
	"strings"
)

// encodeIncDec encodes inc/dec: "r"/"rr" fold the register into the
// opcode; "(RR)" is base+0x0D followed by the register ID.
func encodeIncDec(mn string, base byte, ops []string) ([]byte, error) {
	if len(ops) != 1 {
		return nil, fmt.Errorf("%s needs 1 operand, got %d", mn, len(ops))
	}

	switch classify(ops[0]) {
	case Reg8, Reg16:
		return []byte{base + regID[ops[0]]}, nil
	case Indirect:
		reg, _, err := memOperand(ops[0]) // "(cd)" → "cd"; "(a)" → error
		if err != nil {
			return nil, err
		}
		return []byte{base + 0x0D, regID[reg]}, nil
	case Absolute:
		inside := strings.TrimSuffix(strings.TrimPrefix(ops[0], "("), ")") // "(0xC000)" → "0xC000"
		v, err := strconv.ParseUint(inside, 0, 16)
		if err != nil {
			return nil, fmt.Errorf("%s: bad address %q: %w", mn, ops[0], err)
		}
		return []byte{base + 0x0E, byte(v), byte(v >> 8)}, nil
	}
	return nil, fmt.Errorf("%s: unsupported operand %q", mn, ops[0])
}
