package asm

import (
	"fmt"
	"strconv"
)

// encodeTrap encodes "trap T": F9, then the trap code T.
// Valid codes are 0x00–0x3F (manual: "a trap code (0-63)").
func encodeTrap(ops []string) ([]byte, error) {
	if len(ops) != 1 {
		return nil, fmt.Errorf("trap needs 1 operand, got %d", len(ops))
	}
	v, err := strconv.ParseUint(ops[0], 0, 8) // a number that fits in a byte
	if err != nil {
		return nil, fmt.Errorf("trap: bad code %q: %w", ops[0], err)
	}
	if v > 0x3F { // our choice: catch it here, with a line number
		return nil, fmt.Errorf("trap: code 0x%02X out of range 0x00–0x3F", v)
	}
	return []byte{0xF9, byte(v)}, nil
}
