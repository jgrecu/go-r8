package isa

// Kind is how an operand is written and which values it takes.
type Kind uint8

const (
	R8     Kind = iota + 1 // a–h
	R16                    // ab, cd, ef, gh, sp
	Imm8                   // 0xNN
	Imm16                  // 0xNNNN
	Rel8                   // branch offset, raw byte
	Addr16                 // jmp NN, ld NN, r
	Ind                    // (RR): pointer is a pair or sp
	Idx                    // (RR+N): pointer, plus an unsigned offset byte
	Abs                    // (NN)
	Trap                   // 0x00–0x3F
	Pair                   // ab, cd, ef, gh; not sp (push/pop: DC, EC are push/pop ps)
)

// Enc is where the register operands' bits go.
type Enc uint8

const (
	Implied  Enc = iota // no register bits
	OpReg               // the R8/R16 operand is added to the opcode
	SpecByte            // byte 2: first operand low nibble, second high
	RegByte             // byte 2: one whole register ID (pair or sp)
)

// Arg is one decoded operand. Reg is used by R8, R16, Ind and Idx;
// Val by Imm8, Imm16, Rel8, Addr16, Abs, Trap, and Idx's offset.
type Arg struct {
	Kind Kind
	Reg  Reg
	Val  uint16
}

// Inst is one decoded instruction.
type Inst struct {
	Def  *Def
	Args []Arg
}
