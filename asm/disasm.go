package asm

import (
	"fmt"
	"strings"

	"github.com/jgrecu/go-r8/isa"
)

// Disassemble turns machine code into source text, one instruction per
// line. An error names the byte offset of the instruction that failed.
func Disassemble(src []byte) (string, error) {
	var lines []string
	for pos := 0; pos < len(src); {
		text, size, err := Decode(src[pos:])
		if err != nil {
			return "", fmt.Errorf("byte %d: %w", pos, err)
		}
		lines = append(lines, text)
		pos += size
	}
	return strings.Join(lines, "\n"), nil
}

// Decode reads one instruction from the front of src
// and returns its text and how many bytes it used.
// Errors wrap isa.ErrUnknownOpcode, isa.ErrTruncated or isa.ErrIllegal.
func Decode(src []byte) (string, int, error) {
	in, n, err := isa.Decode(src)
	if err != nil {
		return "", 0, err
	}
	return format(in), n, nil
}

// format writes an instruction in R8 assembly syntax, such as
// "ld c, (ef+0x01)".
func format(in isa.Inst) string {
	if len(in.Args) == 0 {
		return in.Def.Mnemonic()
	}
	parts := make([]string, len(in.Args))
	for i, a := range in.Args {
		parts[i] = formatArg(a)
	}
	return in.Def.Mnemonic() + " " + strings.Join(parts, ", ")
}

// formatArg writes one operand the way the assembler reads it back.
func formatArg(a isa.Arg) string {
	switch a.Kind {
	case isa.R8, isa.R16, isa.Pair:
		return a.Reg.String() // cd
	case isa.Imm8, isa.Rel8, isa.Trap:
		return fmt.Sprintf("0x%02X", a.Val) // 0x0A; a branch keeps its raw offset byte
	case isa.Imm16, isa.Addr16:
		return fmt.Sprintf("0x%04X", a.Val) // 0xC000
	case isa.Ind:
		return "(" + a.Reg.String() + ")" // (cd)
	case isa.Idx:
		return fmt.Sprintf("(%s+0x%02X)", a.Reg, a.Val) // (cd+0x03)
	case isa.Abs:
		return fmt.Sprintf("(0x%04X)", a.Val) // (0xC000)
	}
	panic(fmt.Sprintf("asm: no format for operand kind %d", a.Kind)) // a new isa.Kind needs a case here
}
