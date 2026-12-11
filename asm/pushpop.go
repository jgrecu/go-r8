package asm

import "fmt"

// encodePushPop encodes push r / pop r: the register ID is added to the
// opcode (push a = D0, pop a = E0). Pairs come later (our choice, for now).
func encodePushPop(mn string, base byte, ops []string) ([]byte, error) {
	if len(ops) != 1 {
		return nil, fmt.Errorf("%s needs 1 operand, got %d", mn, len(ops))
	}
	if classify(ops[0]) != Reg8 {
		return nil, fmt.Errorf("%s: only a–h for now, got %q", mn, ops[0])
	}
	return []byte{base + regID[ops[0]]}, nil
}
