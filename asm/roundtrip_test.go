package asm_test

import (
	"bytes"
	"testing"

	"github.com/jgrecu/go-r8/asm"
)

func TestRoundTrip(t *testing.T) {
	sources := []string{
		"halt",
		"nop",
		"inc c",
		"inc ab",
		"dec e",
		"dec cd",
		"ld a, 0x10",
		"ld cd, 0xCAFE",
		"ld a, d",
		"ld c, (ab)",
		"ld b, (cd+0x03)",
		"ld (cd), e",
		"ld (ef+0x0A), d",
		"ld 0x1000, a",
		"ld (ab), 0x0A",
		"inc (cd)",
		"dec (ef)",
		"inc (0x3032)",
		"dec (0x1234)",
		"bra 0xFD",
		"loop: bra loop",
		"beq 0x02",
		"bne 0x0A",
		"bcs 0xFE",
		"bcc 0x10",
		"bmi 0x10",
		"bpl 0xDA",
		"jmp 0x0010",
		"jmp end\nend:",
		"trap 0x20",
		"push a",
		"pop c",
		"push ab",
		"pop gh",
		"call 0x1234",
		"ret",
	}
	for _, src := range sources {
		t.Run(src, func(t *testing.T) {
			b1, err := asm.Assemble(src)
			if err != nil {
				t.Fatalf("assemble %q: %v", src, err)
			}
			text, err := asm.Disassemble(b1)
			if err != nil {
				t.Fatalf("disassemble % X: %v", b1, err)
			}
			b2, err := asm.Assemble(text)
			if err != nil {
				t.Fatalf("reassemble %q: %v", text, err)
			}
			if !bytes.Equal(b1, b2) {
				t.Errorf("% X → %q → % X", b1, text, b2)
			}
		})
	}
}

// TestDecodeReassemblesEveryInstruction decodes every opcode with every
// second byte, then reassembles the text. Anything the disassembler
// prints, the assembler must read back to the same bytes.
func TestDecodeReassemblesEveryInstruction(t *testing.T) {
	t.Parallel()
	for op := range 256 {
		for b1 := range 256 {
			b := []byte{byte(op), byte(b1), 0x34, 0x12} // padded: no form is truncated
			text, n, err := asm.Decode(b)
			if err != nil {
				continue // not an instruction; isa's tests cover the errors
			}
			got, err := asm.Assemble(text)
			if err != nil {
				t.Errorf("% X → %q: reassemble: %v", b[:n], text, err)
				continue
			}
			if !bytes.Equal(got, b[:n]) {
				t.Errorf("% X → %q → % X", b[:n], text, got)
			}
		}
	}
}
