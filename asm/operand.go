package asm

import (
	"strings"

	"github.com/jgrecu/go-r8/isa"
)

type Kind int

const (
	Invalid Kind = iota
	Reg8
	Reg16
	Imm
	Indirect
	Indexed
	Absolute
)

func classify(op string) Kind {
	if r, ok := isa.ParseReg(op); ok {
		if r.Is8() {
			return Reg8
		}
		return Reg16
	}
	switch {
	case strings.HasPrefix(op, "0x"):
		return Imm
	case strings.HasPrefix(op, "(") && strings.HasSuffix(op, ")"):
		if strings.Contains(op, "+") {
			return Indexed
		}
		if strings.HasPrefix(op, "(0x") {
			return Absolute
		}
		return Indirect

	}
	return Invalid
}
