package asm

import (
	"testing"
)

func TestDisassemble(t *testing.T) {
	tests := []struct {
		name    string
		src     []byte
		want    string
		wantErr bool
	}{
		{"empty", nil, "", false},
		{"halt", []byte{0x00}, "halt", false},
		{"nop", []byte{0x01}, "nop", false},
		{"unknown opcode", []byte{0x02}, "", true},
		{"inc a", []byte{0x30}, "inc a", false},
		{"inc c", []byte{0x32}, "inc c", false},
		{"inc h", []byte{0x37}, "inc h", false},
		{"inc ab", []byte{0x38}, "inc ab", false},
		{"inc sp", []byte{0x3C}, "inc sp", false},
		{"dec a", []byte{0x40}, "dec a", false},
		{"dec c", []byte{0x42}, "dec c", false},
		{"dec h", []byte{0x47}, "dec h", false},
		{"dec ab", []byte{0x48}, "dec ab", false},
		{"dec sp", []byte{0x4C}, "dec sp", false},
		{"inc (cd)", []byte{0x3D, 0x09}, "inc (cd)", false},
		{"dec (sp)", []byte{0x4D, 0x0C}, "dec (sp)", false},
		{"inc (a) error", []byte{0x3D, 0x00}, "", true},
		{"inc (RR) truncated", []byte{0x3D}, "", true},
		{"inc (ab) and halt", []byte{0x3D, 0x08, 0x00}, "inc (ab)\nhalt", false},
		{"dec (a) error", []byte{0x4D, 0x00}, "", true},
		{"dec (RR) truncated", []byte{0x4D}, "", true},
		{"dec (ab) and halt", []byte{0x4D, 0x08, 0x00}, "dec (ab)\nhalt", false},
		{"inc (NN)", []byte{0x3E, 0x00, 0xC0}, "inc (0xC000)", false},
		{"dec (NN)", []byte{0x4E, 0x34, 0x12}, "dec (0x1234)", false},
		{"inc (NN) truncated", []byte{0x3E, 0x00}, "", true},
		{"inc (NN) and halt", []byte{0x3E, 0x00, 0xC0, 0x00}, "inc (0xC000)\nhalt", false},
		{"dec (NN) truncated", []byte{0x4E, 0x34}, "", true},
		{"dec (NN) and halt", []byte{0x4E, 0x34, 0x12, 0x00}, "dec (0x1234)\nhalt", false},
		{"ld a, N", []byte{0x10, 0x0A}, "ld a, 0x0A", false},
		{"ld h, N", []byte{0x17, 0xFF}, "ld h, 0xFF", false},
		{"ld r, N truncated", []byte{0x10}, "", true},
		{"two instructions", []byte{0x10, 0x0A, 0x30}, "ld a, 0x0A\ninc a", false},
		{"program.asm, first part", []byte{0x10, 0x0A, 0x40}, "ld a, 0x0A\ndec a", false},
		// branches: F0–F6, opcode then the raw distance byte
		{"bra", []byte{0xF0, 0xFC}, "bra 0xFC", false},
		{"bne", []byte{0xF2, 0xFD}, "bne 0xFD", false},
		{"bpl", []byte{0xF6, 0x02}, "bpl 0x02", false},
		{"branch truncated", []byte{0xF2}, "", true},
		{"program.asm", []byte{0x10, 0x0A, 0x40, 0xF2, 0xFD, 0x00}, "ld a, 0x0A\ndec a\nbne 0xFD\nhalt", false},
		// jmp
		{"jmp", []byte{0xF7, 0x34, 0x12}, "jmp 0x1234", false},
		{"jmp truncated", []byte{0xF7, 0x34}, "", true},
		{"jmp then halt", []byte{0xF7, 0x34, 0x12, 0x00}, "jmp 0x1234\nhalt", false},
		// ld rr, NN
		{"ld ab, NN", []byte{0x18, 0xFE, 0xCA}, "ld ab, 0xCAFE", false},
		{"ld sp, NN", []byte{0x1C, 0x00, 0x01}, "ld sp, 0x0100", false},
		{"ld rr, NN truncated", []byte{0x1C, 0x00}, "", true},
		{"ld sp, NN then halt", []byte{0x1C, 0x00, 0x01, 0x00}, "ld sp, 0x0100\nhalt", false},
		{"ld R1, R2", []byte{0x1E, 0x40}, "ld a, e", false},
		{"ld cd, ef", []byte{0x1E, 0xA9}, "ld cd, ef", false},
		{"ld R1, R2 truncated", []byte{0x1E}, "", true},
		{"ld R1, R2 bad register", []byte{0x1E, 0xF2}, "", true},
		{"ld a, cd: mixed sizes", []byte{0x1E, 0x90}, "", true},
		{"ld cd, a: mixed sizes", []byte{0x1E, 0x09}, "", true},
		{"ld a, sp: mixed sizes", []byte{0x1E, 0xC0}, "", true},
		{"ld cd, sp: both 16-bit, still decodes", []byte{0x1E, 0xC9}, "ld cd, sp", false},
		{"ld a, (cd)", []byte{0x1D, 0x90}, "ld a, (cd)", false},
		{"ld c, (ef)", []byte{0x1D, 0xA2}, "ld c, (ef)", false},
		{"ld c, (ab) and halt", []byte{0x1D, 0x82, 0x00}, "ld c, (ab)\nhalt", false},
		{"ld R, (RR) truncated", []byte{0x1D}, "", true},
		{"ld (cd), a", []byte{0x28, 0x09}, "ld (cd), a", false},
		{"ld (ab), c and halt", []byte{0x28, 0x28, 0x00}, "ld (ab), c\nhalt", false},
		{"ld (RR), R truncated", []byte{0x28}, "", true},
		{"ld c, (ef+1)", []byte{0x1F, 0xA2, 0x01}, "ld c, (ef+0x01)", false},
		{"ld R, (RR+N) truncated", []byte{0x1F, 0xA2}, "", true},
		{"ld c, (ab+10) and halt", []byte{0x1F, 0x82, 0x0A, 0x00}, "ld c, (ab+0x0A)\nhalt", false},
		{"ld (ef+1), c", []byte{0x2F, 0x2A, 0x01}, "ld (ef+0x01), c", false},
		{"ld (RR+N), R truncated", []byte{0x2F, 0x2A}, "", true},
		{"ld (ab+10), c and halt", []byte{0x2F, 0x28, 0x0A, 0x00}, "ld (ab+0x0A), c\nhalt", false},
		{"ld 20, a", []byte{0x20, 0x20, 0x00}, "ld 0x0020, a", false},
		{"ld NN, r truncated", []byte{0x23, 0x2A}, "", true},
		{"ld 0x1234, h and halt", []byte{0x27, 0x34, 0x12, 0x00}, "ld 0x1234, h\nhalt", false},
		{"two lines", []byte{0x14, 0x09, 0x1E, 0x40}, "ld e, 0x09\nld a, e", false},
		{"ld (RR), N bad register", []byte{0x29, 0x20, 0xFF}, "", true},
		{"ld (cd), 0xFF", []byte{0x29, 0x09, 0xFF}, "ld (cd), 0xFF", false},
		{"ld (RR), N truncated", []byte{0x29, 0x09}, "", true},
		{"ld (ab), 0x01 and halt", []byte{0x29, 0x08, 0x01, 0x00}, "ld (ab), 0x01\nhalt", false},
		{"ld (RR), N error", []byte{0x29, 0x00, 0xFF}, "", true},
		// trap
		{"trap", []byte{0xF9, 0x20}, "trap 0x20", false},
		{"trap last code", []byte{0xF9, 0x3F}, "trap 0x3F", false},
		{"trap code too big", []byte{0xF9, 0x40}, "", true},
		{"trap truncated", []byte{0xF9}, "", true},
		{"trap then halt", []byte{0xF9, 0x20, 0x00}, "trap 0x20\nhalt", false},
		// push / pop (a–h only for now)
		{"push a", []byte{0xD0}, "push a", false},
		{"push h", []byte{0xD7}, "push h", false},
		{"pop a", []byte{0xE0}, "pop a", false},
		{"pop c", []byte{0xE2}, "pop c", false},
		{"push ab", []byte{0xD8}, "push ab", false},
		{"pop gh", []byte{0xEB}, "pop gh", false},
		{"push ps not implemented", []byte{0xDC}, "", true},

		// strict, like cpu: a pointer must be a pair or sp, a data register a–h
		{"ld b, (a): 8-bit pointer", []byte{0x1D, 0x01}, "", true},
		{"ld sp, (cd): 16-bit target", []byte{0x1D, 0x9C}, "", true},
		{"ld (a), cd: 8-bit pointer", []byte{0x28, 0x90}, "", true},
		{"ld b, (a+N): 8-bit pointer", []byte{0x1F, 0x01, 0x00}, "", true},
		{"ld (a+N), cd: 8-bit pointer", []byte{0x2F, 0x90, 0x00}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Disassemble(tt.src)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
