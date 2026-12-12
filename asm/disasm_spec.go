package asm

import (
	"fmt"

	"github.com/jgrecu/go-r8/isa"
)

var branchName = []string{"bra", "beq", "bne", "bcs", "bcc", "bmi", "bpl"}

// splitSpec reads a spec byte: source (from) in the left digit,
// target (to) in the right. It returns the two register names.
func splitSpec(b byte) (to, from string, err error) {
	f, t := isa.Reg(b>>4), isa.Reg(b&0x0F)
	if !f.Valid() || !t.Valid() {
		return "", "", fmt.Errorf("bad register in spec byte 0x%02X", b)
	}
	return t.String(), f.String(), nil
}

// pairName returns the name of a register pair (ab, cd, ef, gh, sp)
// for a plain register-ID byte, or an error for anything else.
func pairName(b byte) (string, error) {
	r := isa.Reg(b)
	if !r.Is16() {
		return "", fmt.Errorf("bad register pair 0x%02X", b)
	}
	return r.String(), nil
}
