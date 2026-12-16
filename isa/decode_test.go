package isa_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/jgrecu/go-r8/isa"
)

// Operand shorthands for the tables below.
func r8(r isa.Reg) isa.Arg              { return isa.Arg{Kind: isa.R8, Reg: r} }
func r16(r isa.Reg) isa.Arg             { return isa.Arg{Kind: isa.R16, Reg: r} }
func imm8(v uint16) isa.Arg             { return isa.Arg{Kind: isa.Imm8, Val: v} }
func imm16(v uint16) isa.Arg            { return isa.Arg{Kind: isa.Imm16, Val: v} }
func rel8(v uint16) isa.Arg             { return isa.Arg{Kind: isa.Rel8, Val: v} }
func addr16(v uint16) isa.Arg           { return isa.Arg{Kind: isa.Addr16, Val: v} }
func ind(r isa.Reg) isa.Arg             { return isa.Arg{Kind: isa.Ind, Reg: r} }
func idx(r isa.Reg, off uint16) isa.Arg { return isa.Arg{Kind: isa.Idx, Reg: r, Val: off} }
func abs(v uint16) isa.Arg              { return isa.Arg{Kind: isa.Abs, Val: v} }
func trap(v uint16) isa.Arg             { return isa.Arg{Kind: isa.Trap, Val: v} }
func pair(r isa.Reg) isa.Arg            { return isa.Arg{Kind: isa.Pair, Reg: r} }

func TestDecode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		b        []byte
		mnemonic string
		args     []isa.Arg
		size     int
	}{
		{"halt", []byte{0x00}, "halt", nil, 1},
		{"nop", []byte{0x01}, "nop", nil, 1},

		// Register in the opcode: both ends of each range.
		{"ld a, N", []byte{0x10, 0x0A}, "ld", []isa.Arg{r8(isa.A), imm8(0x0A)}, 2},
		{"ld h, N", []byte{0x17, 0xFF}, "ld", []isa.Arg{r8(isa.H), imm8(0xFF)}, 2},
		{"ld ab, NN", []byte{0x18, 0xFE, 0xCA}, "ld", []isa.Arg{r16(isa.AB), imm16(0xCAFE)}, 3}, // low byte first
		{"ld sp, NN", []byte{0x1C, 0x00, 0x02}, "ld", []isa.Arg{r16(isa.SP), imm16(0x0200)}, 3},
		{"ld NN, a", []byte{0x20, 0x00, 0xC0}, "ld", []isa.Arg{addr16(0xC000), r8(isa.A)}, 3},
		{"ld NN, h", []byte{0x27, 0x34, 0x12}, "ld", []isa.Arg{addr16(0x1234), r8(isa.H)}, 3},
		{"inc a", []byte{0x30}, "inc", []isa.Arg{r8(isa.A)}, 1},
		{"inc h", []byte{0x37}, "inc", []isa.Arg{r8(isa.H)}, 1},
		{"inc ab", []byte{0x38}, "inc", []isa.Arg{r16(isa.AB)}, 1},
		{"inc sp", []byte{0x3C}, "inc", []isa.Arg{r16(isa.SP)}, 1},
		{"dec a", []byte{0x40}, "dec", []isa.Arg{r8(isa.A)}, 1},
		{"dec h", []byte{0x47}, "dec", []isa.Arg{r8(isa.H)}, 1},
		{"dec ab", []byte{0x48}, "dec", []isa.Arg{r16(isa.AB)}, 1},
		{"dec sp", []byte{0x4C}, "dec", []isa.Arg{r16(isa.SP)}, 1},
		{"push a", []byte{0xD0}, "push", []isa.Arg{r8(isa.A)}, 1},
		{"push h", []byte{0xD7}, "push", []isa.Arg{r8(isa.H)}, 1},
		{"pop a", []byte{0xE0}, "pop", []isa.Arg{r8(isa.A)}, 1},
		{"pop h", []byte{0xE7}, "pop", []isa.Arg{r8(isa.H)}, 1},
		{"push ab", []byte{0xD8}, "push", []isa.Arg{pair(isa.AB)}, 1},
		{"push gh", []byte{0xDB}, "push", []isa.Arg{pair(isa.GH)}, 1},
		{"pop ab", []byte{0xE8}, "pop", []isa.Arg{pair(isa.AB)}, 1},
		{"pop gh", []byte{0xEB}, "pop", []isa.Arg{pair(isa.GH)}, 1},

		// Specifier byte: first operand in the low nibble, second in the high.
		{"ld a, e", []byte{0x1E, 0x40}, "ld", []isa.Arg{r8(isa.A), r8(isa.E)}, 2},
		{"ld cd, sp", []byte{0x1E, 0xC9}, "ld", []isa.Arg{r16(isa.CD), r16(isa.SP)}, 2},
		{"ld a, (cd)", []byte{0x1D, 0x90}, "ld", []isa.Arg{r8(isa.A), ind(isa.CD)}, 2},
		{"ld h, (sp)", []byte{0x1D, 0xC7}, "ld", []isa.Arg{r8(isa.H), ind(isa.SP)}, 2},
		{"ld (cd), a", []byte{0x28, 0x09}, "ld", []isa.Arg{ind(isa.CD), r8(isa.A)}, 2},
		{"ld c, (ef+0x01)", []byte{0x1F, 0xA2, 0x01}, "ld", []isa.Arg{r8(isa.C), idx(isa.EF, 0x01)}, 3},
		{"ld (ef+0x0A), d", []byte{0x2F, 0x3A, 0x0A}, "ld", []isa.Arg{idx(isa.EF, 0x0A), r8(isa.D)}, 3},

		// Single-register byte: the whole byte is a pair or sp.
		{"ld (sp), N", []byte{0x29, 0x0C, 0x07}, "ld", []isa.Arg{ind(isa.SP), imm8(0x07)}, 3},
		{"inc (cd)", []byte{0x3D, 0x09}, "inc", []isa.Arg{ind(isa.CD)}, 2},
		{"dec (sp)", []byte{0x4D, 0x0C}, "dec", []isa.Arg{ind(isa.SP)}, 2},

		// Absolute addresses, low byte first.
		{"inc (NN)", []byte{0x3E, 0x00, 0xC0}, "inc", []isa.Arg{abs(0xC000)}, 3},
		{"dec (NN)", []byte{0x4E, 0x34, 0x12}, "dec", []isa.Arg{abs(0x1234)}, 3},
		{"jmp NN", []byte{0xF7, 0x34, 0x12}, "jmp", []isa.Arg{addr16(0x1234)}, 3},
		{"call NN", []byte{0xF8, 0x34, 0x12}, "call", []isa.Arg{addr16(0x1234)}, 3},
		{"ret", []byte{0x07}, "ret", nil, 1},

		// Branches keep the raw offset byte.
		{"bra", []byte{0xF0, 0xFD}, "bra", []isa.Arg{rel8(0xFD)}, 2},
		{"beq", []byte{0xF1, 0x02}, "beq", []isa.Arg{rel8(0x02)}, 2},
		{"bne", []byte{0xF2, 0x02}, "bne", []isa.Arg{rel8(0x02)}, 2},
		{"bcs", []byte{0xF3, 0x02}, "bcs", []isa.Arg{rel8(0x02)}, 2},
		{"bcc", []byte{0xF4, 0x02}, "bcc", []isa.Arg{rel8(0x02)}, 2},
		{"bmi", []byte{0xF5, 0x02}, "bmi", []isa.Arg{rel8(0x02)}, 2},
		{"bpl", []byte{0xF6, 0x80}, "bpl", []isa.Arg{rel8(0x80)}, 2},

		{"trap 0x20", []byte{0xF9, 0x20}, "trap", []isa.Arg{trap(0x20)}, 2},
		{"trap 0x3F, the highest code", []byte{0xF9, 0x3F}, "trap", []isa.Arg{trap(0x3F)}, 2},

		// Decode reads one instruction and ignores what follows.
		{"inc a, then halt", []byte{0x30, 0x00}, "inc", []isa.Arg{r8(isa.A)}, 1},
		{"ld a, N, then more", []byte{0x10, 0x05, 0xFF, 0xFF}, "ld", []isa.Arg{r8(isa.A), imm8(0x05)}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in, n, err := isa.Decode(tt.b)
			if err != nil {
				t.Fatalf("Decode(% X): %v", tt.b, err)
			}
			if n != tt.size {
				t.Errorf("size = %d, want %d", n, tt.size)
			}
			if in.Def == nil {
				t.Fatal("Def = nil")
			}
			if in.Def.Mnemonic() != tt.mnemonic {
				t.Errorf("mnemonic = %q, want %q", in.Def.Mnemonic(), tt.mnemonic)
			}
			if !slices.Equal(in.Args, tt.args) {
				t.Errorf("args = %+v, want %+v", in.Args, tt.args)
			}
		})
	}
}

func TestDecodeErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		b    []byte
		want error
	}{
		{"empty", nil, isa.ErrTruncated},

		{"0x02: not in the manual", []byte{0x02}, isa.ErrUnknownOpcode},
		{"0xDC: push ps, not implemented", []byte{0xDC}, isa.ErrUnknownOpcode},
		{"0xEC: pop ps, not implemented", []byte{0xEC}, isa.ErrUnknownOpcode},
		{"0xFF", []byte{0xFF}, isa.ErrUnknownOpcode},

		{"ld R, N: no value", []byte{0x10}, isa.ErrTruncated},
		{"ld RR, NN: one value byte", []byte{0x18, 0xFE}, isa.ErrTruncated},
		{"ld R1, R2: no specifier", []byte{0x1E}, isa.ErrTruncated},
		{"ld R, (RR+N): no offset", []byte{0x1F, 0xA2}, isa.ErrTruncated},
		{"inc (RR): no register byte", []byte{0x3D}, isa.ErrTruncated},
		{"inc (NN): one address byte", []byte{0x3E, 0x00}, isa.ErrTruncated},
		{"bra: no offset", []byte{0xF0}, isa.ErrTruncated},
		{"jmp: one address byte", []byte{0xF7, 0x34}, isa.ErrTruncated},
		{"trap: no code", []byte{0xF9}, isa.ErrTruncated},

		// ld R1, R2: both registers the same size, both defined.
		{"ld a, cd: mixed sizes", []byte{0x1E, 0x90}, isa.ErrIllegal},
		{"ld cd, a: mixed sizes", []byte{0x1E, 0x09}, isa.ErrIllegal},
		{"ld a, sp: mixed sizes", []byte{0x1E, 0xC0}, isa.ErrIllegal},
		{"ld R1, R2: source 0xF", []byte{0x1E, 0xF2}, isa.ErrIllegal},
		{"ld R1, R2: target 0xD", []byte{0x1E, 0x2D}, isa.ErrIllegal},

		// Strict, like cpu: a pointer must be a pair or sp, a data register a–h.
		{"ld R, (RR): 8-bit pointer", []byte{0x1D, 0x01}, isa.ErrIllegal},
		{"ld R, (RR): 16-bit target", []byte{0x1D, 0x9C}, isa.ErrIllegal},
		{"ld (RR), R: 8-bit pointer", []byte{0x28, 0x90}, isa.ErrIllegal},
		{"ld R, (RR+N): 8-bit pointer", []byte{0x1F, 0x01, 0x00}, isa.ErrIllegal},
		{"ld (RR+N), R: 8-bit pointer", []byte{0x2F, 0x90, 0x00}, isa.ErrIllegal},

		// A single-register byte must be a whole pair or sp ID.
		{"ld (RR), N: 8-bit pointer", []byte{0x29, 0x00, 0x07}, isa.ErrIllegal},
		{"ld (RR), N: nonzero left digit", []byte{0x29, 0x98, 0x07}, isa.ErrIllegal},
		{"inc (a)", []byte{0x3D, 0x00}, isa.ErrIllegal},
		{"inc (RR): nonzero left digit", []byte{0x3D, 0x98}, isa.ErrIllegal},
		{"inc (RR): undefined 0xD", []byte{0x3D, 0x0D}, isa.ErrIllegal},
		{"dec (RR): undefined 0xF", []byte{0x4D, 0x0F}, isa.ErrIllegal},

		{"trap 0x40: above 0x3F", []byte{0xF9, 0x40}, isa.ErrIllegal},
		{"trap 0xFF", []byte{0xF9, 0xFF}, isa.ErrIllegal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in, n, err := isa.Decode(tt.b)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Decode(% X) error = %v, want %v", tt.b, err, tt.want)
			}
			if n != 0 || in.Def != nil || in.Args != nil {
				t.Errorf("on error, want zero Inst and size 0, got %+v, %d", in, n)
			}
		})
	}
}

// TestDecodeErrorText pins the messages. cmd/asm reports the first one
// as "byte 1: unknown opcode 0x02".
func TestDecodeErrorText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		b    []byte
		want string
	}{
		{[]byte{0x02}, "unknown opcode 0x02"},
		{nil, "truncated: need 1 byte, have 0"},
		{[]byte{0x18, 0xFE}, "ld: truncated: need 3 bytes, have 2"},
		{[]byte{0xF9}, "trap: truncated: need 2 bytes, have 1"},
		{[]byte{0x1E, 0x90}, "ld: illegal operand 0x90"},
		{[]byte{0x3D, 0x98}, "inc: illegal operand 0x98"},
		{[]byte{0xF9, 0x40}, "trap: illegal operand 0x40"},
	}
	for _, tt := range tests {
		_, _, err := isa.Decode(tt.b)
		if err == nil || err.Error() != tt.want {
			t.Errorf("Decode(% X) error = %v, want %q", tt.b, err, tt.want)
		}
	}
}

// TestDecodeEveryTwoBytePrefix tries every opcode with every second byte,
// padded so no form is truncated. Each result must be well formed.
func TestDecodeEveryTwoBytePrefix(t *testing.T) {
	t.Parallel()
	for op := range 256 {
		for b1 := range 256 {
			b := []byte{byte(op), byte(b1), 0x00, 0x00}
			in, n, err := isa.Decode(b)
			checkDecoded(t, b, in, n, err)
			if errors.Is(err, isa.ErrTruncated) {
				t.Errorf("Decode(% X): truncated, but 4 bytes cover every form", b)
			}
		}
	}
}

func FuzzDecode(f *testing.F) {
	for _, seed := range [][]byte{
		nil,
		{0x00},
		{0x10, 0x0A},
		{0x18, 0xFE, 0xCA},
		{0x1E, 0xC9},
		{0x1F, 0xA2, 0x01},
		{0x29, 0x0C, 0x07},
		{0x3D, 0x98},
		{0xF0, 0xFD},
		{0xF9, 0x40},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		in, n, err := isa.Decode(b)
		checkDecoded(t, b, in, n, err)
	})
}

// checkDecoded checks what holds for any input: an error is one of the
// sentinels with a zero result; otherwise the size fits the input and the
// form, and every operand has its form's kind and a value that kind allows.
func checkDecoded(t *testing.T, b []byte, in isa.Inst, n int, err error) {
	t.Helper()
	if err != nil {
		if !errors.Is(err, isa.ErrUnknownOpcode) && !errors.Is(err, isa.ErrTruncated) && !errors.Is(err, isa.ErrIllegal) {
			t.Errorf("Decode(% X): error %v is not a sentinel", b, err)
		}
		if n != 0 || in.Def != nil {
			t.Errorf("Decode(% X): error with nonzero result %+v, %d", b, in, n)
		}
		return
	}
	if in.Def == nil {
		t.Fatalf("Decode(% X): nil Def without an error", b)
	}
	if n != in.Def.Size() || n > len(b) {
		t.Errorf("Decode(% X): size %d, Def.Size() %d, input %d bytes", b, n, in.Def.Size(), len(b))
	}
	if len(in.Args) != len(in.Def.Args()) {
		t.Fatalf("Decode(% X): %d args, form has %d", b, len(in.Args), len(in.Def.Args()))
	}
	for i, a := range in.Args {
		if a.Kind != in.Def.Args()[i] {
			t.Errorf("Decode(% X): arg %d kind %d, form says %d", b, i, a.Kind, in.Def.Args()[i])
		}
		if !argOK(a) {
			t.Errorf("Decode(% X): arg %d %+v out of range for its kind", b, i, a)
		}
	}
}

// argOK reports whether a's register or value is one its kind allows.
func argOK(a isa.Arg) bool {
	switch a.Kind {
	case isa.R8:
		return a.Reg.Is8() && a.Val == 0
	case isa.R16, isa.Ind:
		return a.Reg.Is16() && a.Val == 0
	case isa.Idx:
		return a.Reg.Is16() && a.Val <= 0xFF
	case isa.Imm8, isa.Rel8:
		return a.Reg == 0 && a.Val <= 0xFF
	case isa.Trap:
		return a.Reg == 0 && a.Val <= 0x3F
	case isa.Imm16, isa.Addr16, isa.Abs:
		return a.Reg == 0
	case isa.Pair:
		return a.Reg.IsPair() && a.Val == 0
	}
	return false
}
