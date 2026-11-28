package asm

import (
	"fmt"
	"strconv"
)

// encodeJmp encodes "jmp NN": F7, then the address low byte first.
// The operand is a number (0x1234) or a label name (end).
func encodeJmp(ops []string, labels map[string]int, final bool) ([]byte, error) {
	if len(ops) != 1 {
		return nil, fmt.Errorf("jmp needs 1 operand, got %d", len(ops))
	}
	op := ops[0]

	var addr uint64
	if classify(op) == Imm {
		// a number: parse it, it must fit in 16 bits
		v, err := strconv.ParseUint(op, 0, 16)
		if err != nil {
			return nil, fmt.Errorf("jmp: bad address %q: %w", op, err)
		}
		addr = v
	} else {
		// a label: look it up
		a, ok := labels[op]
		if !ok && final {
			return nil, fmt.Errorf("jmp: unknown label %q", op)
		}
		addr = uint64(a) // in pass 1 a missing label gives 0, a placeholder
	}

	return []byte{0xF7, byte(addr), byte(addr >> 8)}, nil // low byte, then high byte
}
