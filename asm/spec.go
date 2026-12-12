package asm

import "github.com/jgrecu/go-r8/isa"

// regID returns the ID of register name s. Callers have already
// classified s as a register, so an unknown name can't reach here.
func regID(s string) byte {
	r, _ := isa.ParseReg(s) // ok is known true: see above
	return byte(r)
}

// specByte packs two register IDs: source in the left hex digit, target in the right.
func specByte(src, dst string) byte {
	return regID(src)<<4 | regID(dst)
}
