package asm

import (
	"fmt"
	"strconv"
)

// Branch opcodes,from the manual.
var branchOp = map[string]byte{
	"bra": 0xF0, "beq": 0xF1, "bne": 0xF2, "bcs": 0xF3,
	"bcc": 0xF4, "bmi": 0xF5, "bpl": 0xF6,
}

// encodeBranch encodes "bxx label": opcode, then a signed distance
// counted from the instruction after the branch.
func encodeBranch(mn string, ops []string, addr int, labels map[string]int, final bool) ([]byte, error) {
	if len(ops) != 1 {
		return nil, fmt.Errorf("%s needs 1 operand, got %d", mn, len(ops))
	}
	op := ops[0]

	if classify(op) == Imm {
		// a number: parse it, it must fit in 8 bits
		v, err := strconv.ParseUint(op, 0, 8)
		if err != nil {
			return nil, fmt.Errorf("%s: bad address %q: %w", mn, op, err)
		}
		return []byte{branchOp[mn], byte(v)}, nil
	}
	target, ok := labels[ops[0]]
	if !ok {
		if final {
			return nil, fmt.Errorf("%s: unknown label %q", mn, ops[0])
		}
		return []byte{branchOp[mn], 0}, nil // pass 1: size is all that matters
	}

	next := addr + 2
	dist := target - next
	if dist < -128 || dist > 127 {
		return nil, fmt.Errorf("%s: %q is %d bytes away, too far (use jmp)", mn, ops[0], dist)
	}
	return []byte{branchOp[mn], byte(int8(dist))}, nil

}
