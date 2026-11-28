package asm

import "fmt"

// encodeNoOperands encodes one-byte instructions such as halt and nop.
func encodeNoOperands(mn string, op byte, ops []string) ([]byte, error) {
	if len(ops) != 0 {
		return nil, fmt.Errorf("%s takes no operands, got %d", mn, len(ops))
	}
	return []byte{op}, nil
}
