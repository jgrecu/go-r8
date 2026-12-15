package asm

import (
	"bytes"
	"strings"
	"testing"
)

func TestAssemble(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    []byte
		wantErr bool
	}{
		{"empty", "", nil, false},
		{"inc then halt", "inc c\nhalt", []byte{0x32, 0x00}, false},
		{"inc sp", "inc sp", []byte{0x3C}, false},
		{"dec ab", "dec ab", []byte{0x48}, false},
		{"nop", "nop", []byte{0x01}, false},
		{"halt with operand", "halt a", nil, true},
		{"inc a number", "inc 0x05", nil, true},
		{"inc (cd)", "inc (cd)", []byte{0x3D, 0x09}, false},
		{"dec (sp)", "dec (sp)", []byte{0x4D, 0x0C}, false},
		{"inc (a) error", "inc (a)", nil, true},
		{"inc (NN)", "inc (0xC000)", []byte{0x3E, 0x00, 0xC0}, false},
		{"dec (NN)", "dec (0x1234)", []byte{0x4E, 0x34, 0x12}, false},
		{"inc (NN) too big", "inc (0x10000)", nil, true},
		{"ld r, N", " ld e, 0x09", []byte{0x14, 0x09}, false},
		{"ld R1, R2", "ld a, e", []byte{0x1E, 0x40}, false},
		{"ld r, (RR+N)", "ld a, (sp+0x01)", []byte{0x1F, 0xC0, 0x01}, false},
		{"ld r, (RR)", "ld a, (cd)", []byte{0x1D, 0x90}, false},
		// ld rr, NN
		{"ld rr, NN", "ld ab, 0xCAFE", []byte{0x18, 0xFE, 0xCA}, false},
		{"ld sp, NN", "ld sp, 0x0100", []byte{0x1C, 0x00, 0x01}, false},
		{"ld rr, NN too big", "ld ab, 0x10000", nil, true},
		// ld R1, R2 with pairs
		{"ld rr, rr", "ld cd, ef", []byte{0x1E, 0xA9}, false},
		{"ld mixed sizes", "ld a, cd", nil, true},
		// loads from memory
		{"ld R, (RR)", "ld a, (cd)", []byte{0x1D, 0x90}, false},
		{"ld R, (RR+N)", "ld a, (sp+0x01)", []byte{0x1F, 0xC0, 0x01}, false},
		{"ld pointer not a pair", "ld a, (a)", nil, true},
		// stores
		{"ld NN, r", "ld 0x1234, a", []byte{0x20, 0x34, 0x12}, false},
		{"ld (RR), R", "ld (gh), b", []byte{0x28, 0x1B}, false},
		{"ld (RR), N", "ld (cd), 0xFF", []byte{0x29, 0x09, 0xFF}, false},
		{"ld (RR+N), R", "ld (sp+0x04), a", []byte{0x2F, 0x0C, 0x04}, false},
		{"two lines", "ld e, 0x09\nld a, e", []byte{0x14, 0x09, 0x1E, 0x40}, false},
		{"value too big", "ld h, 0x100", nil, true},
		{"unknown mnemonic", "frob a", nil, true},
		{"forward jump", "jmp skip\nld a, 0x01\nskip: ld b, 0x02", []byte{0xF7, 0x05, 0x00, 0x10, 0x01, 0x11, 0x02}, false},
		{"unknown label", "jmp nowhere", nil, true},
		{"backward jump", "top: ld a, 0x01\njmp top", []byte{0x10, 0x01, 0xF7, 0x00, 0x00}, false},
		{"label alone", "ld a, 0x01\nend:", []byte{0x10, 0x01}, false},
		{"branch back", "loop: ld a, 0x01\nbra loop", []byte{0x10, 0x01, 0xF0, 0xFC}, false},
		{"branch forward", "bne done\nld a, 0x05\ndone: ld a, 0x01", []byte{0xF2, 0x02, 0x10, 0x05, 0x10, 0x01}, false},
		{"branch raw distance", "bne 0xFD", []byte{0xF2, 0xFD}, false},
		{"branch raw too big", "bra 0x100", nil, true},
		{"ignore comments", "ld a, 0x05 ; init", []byte{0x10, 0x05}, false},
		{"ignore just comments on line", "; header\nld a, 0x01", []byte{0x10, 0x01}, false},
		{"ignore comments after label", "x: ; here\nbra x", []byte{0xF0, 0xFE}, false},
		{"label used once", "x: ld a, 0x01\njmp x", []byte{0x10, 0x01, 0xF7, 0x00, 0x00}, false},
		{"duplicate label", "x: ld a, 0x01\nx: ld b, 0x02", nil, true},
		{"branch unknown label", "bra nowhere", nil, true},
		{"branch Uppercase label", "LOOP: bra LOOP", []byte{0xF0, 0xFE}, false},
		{"raw at 2", "ld a, 0x01\nbra 0x02", []byte{0x10, 0x01, 0xF0, 0x02}, false},
		// trap
		{"trap", "trap 0x20", []byte{0xF9, 0x20}, false},
		{"trap last code", "trap 0x3F", []byte{0xF9, 0x3F}, false},
		{"trap code too big", "trap 0x40", nil, true},
		{"trap no operand", "trap", nil, true},
		{"trap a register", "trap a", nil, true},
		// push / pop (a–h only for now)
		{"push a", "push a", []byte{0xD0}, false},
		{"push h", "push h", []byte{0xD7}, false},
		{"pop a", "pop a", []byte{0xE0}, false},
		{"pop c", "pop c", []byte{0xE2}, false},
		{"push ab", "push ab", []byte{0xD8}, false},
		{"pop gh", "pop gh", []byte{0xEB}, false},
		{"push sp not in manual", "push sp", nil, true}, // keep: DC is push ps (p. 48)
		{"pop no operand", "pop", nil, true},
		// jmp numbers, from the old encodeJmp tests
		{"jmp too big", "jmp 0x10000", nil, true},
		{"jmp no operand", "jmp", nil, true},
		// labels in a 16-bit context (manual p. 56)
		{"ld RR, label", "ld cd, data\nhalt\ndata:", []byte{0x19, 0x04, 0x00, 0x00}, false},
		{"ld sp, label", "ld sp, top\ntop: halt", []byte{0x1C, 0x03, 0x00, 0x00}, false},
		{"ld label, R", "ld x, a\nx: halt", []byte{0x20, 0x03, 0x00, 0x00}, false},
		{"ld RR, unknown label", "ld cd, nowhere", nil, true},
		{"label in an 8-bit context", "x: ld a, x", nil, true},
		{"label as a trap code", "x: trap x", nil, true},
		{"label as (NN): numbers only", "x: inc (x)", nil, true},
		// a lowercase register name is always the register (our choice; manual silent)
		{"register name is not a label", "a: nop\njmp a", nil, true},
		{"uppercase register name is a label", "A: nop\njmp A", []byte{0x01, 0xF7, 0x00, 0x00}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Assemble(tt.src)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("got % X, want % X", got, tt.want)
			}
		})
	}
}

// TestAssembleLabelErrorText pins the full messages: the line number,
// then the manual's wording (p. 56). The first is the README's example.
func TestAssembleLabelErrorText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"README example", "ld a, 0x0A\nloop: dec a\nbne lop\nhalt", "line 3: undefined label lop"},
		{"jmp", "jmp BOGUS", "line 1: undefined label BOGUS"},
		{"branch too far", "bra far\n" + strings.Repeat("nop\n", 128) + "far: halt", "line 1: displacement out of range: 0x0080"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := Assemble(tt.src)
			if err == nil || err.Error() != tt.want {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}
