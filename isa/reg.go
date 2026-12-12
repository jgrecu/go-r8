// Package isa describes the R8 instruction set: registers, and later
// the opcode table and byte layout shared by asm and cpu.
package isa

import "fmt"

// Reg is a register ID as the manual numbers them (p. 15). IDs 0xD–0xF
// are undefined; Valid reports whether r names a register.
type Reg byte

// Register IDs.
const (
	A  Reg = iota // 0x0
	B             // 0x1
	C             // 0x2
	D             // 0x3
	E             // 0x4
	F             // 0x5
	G             // 0x6
	H             // 0x7
	AB            // 0x8: A high, B low
	CD            // 0x9
	EF            // 0xA
	GH            // 0xB
	SP            // 0xC: stack pointer
)

// names is indexed by register ID. Its length, SP+1, makes the compiler
// reject a list that is missing a register or has one too many.
var names = [SP + 1]string{"a", "b", "c", "d", "e", "f", "g", "h", "ab", "cd", "ef", "gh", "sp"}

// Valid reports whether r is a defined register, A through SP.
func (r Reg) Valid() bool { return r <= SP }

// Is8 reports whether r is an 8-bit register, A through H.
func (r Reg) Is8() bool { return r <= H }

// IsPair reports whether r is a register pair, AB through GH.
func (r Reg) IsPair() bool { return r >= AB && r <= GH }

// Is16 reports whether r is a 16-bit register: a pair, or SP.
func (r Reg) Is16() bool { return r.IsPair() || r == SP }

// String returns the register's name in assembly syntax, such as "cd".
// An undefined ID formats as "Reg(0xD)".
func (r Reg) String() string {
	if !r.Valid() {
		return fmt.Sprintf("Reg(0x%X)", byte(r))
	}
	return names[r]
}

// ParseReg returns the register named s. Names are lowercase and
// matched exactly, as the assembler writes them.
func ParseReg(s string) (Reg, bool) {
	for i, name := range names {
		if s == name {
			return Reg(i), true
		}
	}
	return 0, false
}
