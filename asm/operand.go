package asm

import (
	"strings"

	"github.com/jgrecu/go-r8/isa"
)

// shape is how an operand is written, before it is matched to an isa.Kind:
// "0x05" is shapeImm, which can be an Imm8, Imm16, Rel8, Addr16 or Trap.
type shape int

const (
	shapeInvalid shape = iota
	shapeReg8
	shapeReg16
	shapeImm
	shapeIndirect
	shapeIndexed
	shapeAbsolute
)

// classify returns the shape of operand text op. A word that is no other
// shape is shapeInvalid; fits treats it as a label.
func classify(op string) shape {
	if r, ok := isa.ParseReg(op); ok {
		if r.Is8() {
			return shapeReg8
		}
		return shapeReg16
	}
	switch {
	case strings.HasPrefix(op, "0x"):
		return shapeImm
	case strings.HasPrefix(op, "(") && strings.HasSuffix(op, ")"):
		if strings.Contains(op, "+") {
			return shapeIndexed
		}
		if strings.HasPrefix(op, "(0x") {
			return shapeAbsolute
		}
		return shapeIndirect

	}
	return shapeInvalid
}
