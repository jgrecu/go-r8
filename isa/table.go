package isa

import "slices"

// Def is one instruction form from the opcode table (manual p. 19).
// It is read-only: the only Defs are the table's, from Forms and Decode,
// and its fields are reached through methods. Args are in source order.
// For SpecByte, that order also fixes the nibbles: the first register
// operand goes in the low nibble.
type Def struct {
	mnemonic string
	op       byte // opcode, or the base opcode for OpReg
	args     []Kind
	enc      Enc
}

// Mnemonic returns the form's mnemonic, such as "ld".
func (d *Def) Mnemonic() string { return d.mnemonic }

// Op returns the form's opcode, or for OpReg its base opcode: the opcode
// for register ID 0 of the operand's kind.
func (d *Def) Op() byte { return d.op }

// Args returns the form's operand kinds in source order. The slice is
// a copy: changing it doesn't change the form.
func (d *Def) Args() []Kind { return slices.Clone(d.args) }

var defs = []Def{
	{"halt", 0x00, nil, Implied},
	{"nop", 0x01, nil, Implied},
	{"ret", 0x07, nil, Implied},

	{"ld", 0x10, []Kind{R8, Imm8}, OpReg},   // 10–17
	{"ld", 0x10, []Kind{R16, Imm16}, OpReg}, // 18–1C
	{"ld", 0x1D, []Kind{R8, Ind}, SpecByte},
	{"ld", 0x1E, []Kind{R8, R8}, SpecByte},
	{"ld", 0x1E, []Kind{R16, R16}, SpecByte},
	{"ld", 0x1F, []Kind{R8, Idx}, SpecByte},
	{"ld", 0x20, []Kind{Addr16, R8}, OpReg}, // 20–27
	{"ld", 0x28, []Kind{Ind, R8}, SpecByte},
	{"ld", 0x29, []Kind{Ind, Imm8}, RegByte},
	{"ld", 0x2F, []Kind{Idx, R8}, SpecByte},

	{"inc", 0x30, []Kind{R8}, OpReg},  // 30–37
	{"inc", 0x30, []Kind{R16}, OpReg}, // 38–3C
	{"inc", 0x3D, []Kind{Ind}, RegByte},
	{"inc", 0x3E, []Kind{Abs}, Implied},

	{"dec", 0x40, []Kind{R8}, OpReg},  // 40–47
	{"dec", 0x40, []Kind{R16}, OpReg}, // 48–4C
	{"dec", 0x4D, []Kind{Ind}, RegByte},
	{"dec", 0x4E, []Kind{Abs}, Implied},

	{"push", 0xD0, []Kind{R8}, OpReg},   // D0–D7
	{"push", 0xD0, []Kind{Pair}, OpReg}, // D8–DB (our choice: high byte first)
	{"pop", 0xE0, []Kind{R8}, OpReg},    // E0–E7
	{"pop", 0xE0, []Kind{Pair}, OpReg},  // E8–EB

	{"bra", 0xF0, []Kind{Rel8}, Implied},
	{"beq", 0xF1, []Kind{Rel8}, Implied},
	{"bne", 0xF2, []Kind{Rel8}, Implied},
	{"bcs", 0xF3, []Kind{Rel8}, Implied},
	{"bcc", 0xF4, []Kind{Rel8}, Implied},
	{"bmi", 0xF5, []Kind{Rel8}, Implied},
	{"bpl", 0xF6, []Kind{Rel8}, Implied},
	{"jmp", 0xF7, []Kind{Addr16}, Implied},
	{"call", 0xF8, []Kind{Addr16}, Implied}, // NN low byte first, like jmp (our choice)
	{"trap", 0xF9, []Kind{Trap}, Implied},
}

// Size is the instruction's length in bytes: the opcode, a specifier
// byte for SpecByte and RegByte, and each operand's value bytes
// (1 for Imm8, Rel8, Trap and Idx; 2 for Imm16, Addr16 and Abs).
func (d *Def) Size() int {
	n := 1 // opcode
	if d.enc == SpecByte || d.enc == RegByte {
		n++
	}
	for _, k := range d.args {
		switch k {
		case Imm8, Rel8, Trap, Idx:
			n++
		case Imm16, Addr16, Abs:
			n += 2
		}
	}
	return n
}

// byOp lists the forms each opcode can decode as. An OpReg form fills
// one slot per register its kind allows (R8: A–H, R16: AB–SP).
var byOp [256][]*Def

// byMnemonic lists each mnemonic's forms in table order.
var byMnemonic = map[string][]*Def{}

func init() {
	for i := range defs {
		d := &defs[i]
		byMnemonic[d.mnemonic] = append(byMnemonic[d.mnemonic], d)
		if d.enc != OpReg {
			byOp[d.op] = append(byOp[d.op], d)
			continue
		}
		first, last := regRange(d.args)
		for r := first; r <= last; r++ {
			byOp[d.op+byte(r)] = append(byOp[d.op+byte(r)], d)
		}
	}
}

// regRange returns the registers an OpReg form's register operand
// allows: A–H for R8, AB–SP for R16.
func regRange(args []Kind) (first, last Reg) {
	for _, k := range args {
		switch k {
		case R8:
			return A, H
		case R16:
			return AB, SP
		case Pair:
			return AB, GH
		}
	}
	panic("isa: OpReg form without an R8 or R16 operand") // a bug in defs; TestTableRows catches it
}
