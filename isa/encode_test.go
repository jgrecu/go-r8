package isa_test

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/jgrecu/go-r8/isa"
)

// form returns mnemonic's form with exactly these operand kinds.
func form(t *testing.T, mnemonic string, kinds ...isa.Kind) *isa.Def {
	t.Helper()
	for _, d := range isa.Forms(mnemonic) {
		if slices.Equal(d.Args(), kinds) {
			return d
		}
	}
	t.Fatalf("no form %s %v", mnemonic, kinds)
	return nil
}

func TestForms(t *testing.T) {
	t.Parallel()
	type row struct {
		op   byte
		args string
	}
	tests := []struct {
		mnemonic string
		want     []row // in table order
	}{
		{"halt", []row{{0x00, "[]"}}},
		{"ld", []row{
			{0x10, fmt.Sprint([]isa.Kind{isa.R8, isa.Imm8})},
			{0x10, fmt.Sprint([]isa.Kind{isa.R16, isa.Imm16})},
			{0x1D, fmt.Sprint([]isa.Kind{isa.R8, isa.Ind})},
			{0x1E, fmt.Sprint([]isa.Kind{isa.R8, isa.R8})},
			{0x1E, fmt.Sprint([]isa.Kind{isa.R16, isa.R16})},
			{0x1F, fmt.Sprint([]isa.Kind{isa.R8, isa.Idx})},
			{0x20, fmt.Sprint([]isa.Kind{isa.Addr16, isa.R8})},
			{0x28, fmt.Sprint([]isa.Kind{isa.Ind, isa.R8})},
			{0x29, fmt.Sprint([]isa.Kind{isa.Ind, isa.Imm8})},
			{0x2F, fmt.Sprint([]isa.Kind{isa.Idx, isa.R8})},
		}},
		{"inc", []row{
			{0x30, fmt.Sprint([]isa.Kind{isa.R8})},
			{0x30, fmt.Sprint([]isa.Kind{isa.R16})},
			{0x3D, fmt.Sprint([]isa.Kind{isa.Ind})},
			{0x3E, fmt.Sprint([]isa.Kind{isa.Abs})},
		}},
		{"bne", []row{{0xF2, fmt.Sprint([]isa.Kind{isa.Rel8})}}},
		{"trap", []row{{0xF9, fmt.Sprint([]isa.Kind{isa.Trap})}}},
	}
	for _, tt := range tests {
		t.Run(tt.mnemonic, func(t *testing.T) {
			t.Parallel()
			var got []row
			for _, d := range isa.Forms(tt.mnemonic) {
				if d.Mnemonic() != tt.mnemonic {
					t.Errorf("form 0x%02X has mnemonic %q", d.Op(), d.Mnemonic())
				}
				got = append(got, row{d.Op(), fmt.Sprint(d.Args())})
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("forms = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormsUnknown(t *testing.T) {
	t.Parallel()
	for _, mn := range []string{"frob", "", "LD", " ld", "ld "} { // exact, lowercase names only
		if got := isa.Forms(mn); got != nil {
			t.Errorf("Forms(%q) = %v, want nil", mn, got)
		}
	}
}

// TestFormsReturnsACopy checks that changing the returned slice leaves
// the table's index alone.
func TestFormsReturnsACopy(t *testing.T) {
	t.Parallel()
	before := isa.Forms("inc")
	if len(before) == 0 {
		t.Fatal("Forms(\"inc\") is empty")
	}
	first := before[0]

	before[0] = nil
	slices.Reverse(before)

	after := isa.Forms("inc")
	if len(after) == 0 || after[0] != first {
		t.Errorf("Forms(\"inc\")[0] = %v after the caller changed its copy, want %v", after[0], first)
	}
}

// TestFormsSharesDecodesDefs pins one kind of handle: a form from Forms
// is the same *Def that Decode returns for its bytes.
func TestFormsSharesDecodesDefs(t *testing.T) {
	t.Parallel()
	in, _, err := isa.Decode([]byte{0x10, 0x0A})
	if err != nil {
		t.Fatal(err)
	}
	forms := isa.Forms("ld")
	if len(forms) == 0 {
		t.Fatal("Forms(\"ld\") is empty")
	}
	if in.Def != forms[0] {
		t.Errorf("Decode's Def %p, Forms(\"ld\")[0] %p: want the same pointer", in.Def, forms[0])
	}
}

func TestEncode(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		mnemonic string
		kinds    []isa.Kind
		args     []isa.Arg
		want     []byte
	}{
		{"halt", "halt", nil, nil, []byte{0x00}},
		{"nop", "nop", nil, nil, []byte{0x01}},

		// Register in the opcode.
		{"ld h, 0xFF", "ld", []isa.Kind{isa.R8, isa.Imm8}, []isa.Arg{r8(isa.H), imm8(0xFF)}, []byte{0x17, 0xFF}},
		{"ld sp, 0x0200", "ld", []isa.Kind{isa.R16, isa.Imm16}, []isa.Arg{r16(isa.SP), imm16(0x0200)}, []byte{0x1C, 0x00, 0x02}},
		{"ld ab, 0xFFFF", "ld", []isa.Kind{isa.R16, isa.Imm16}, []isa.Arg{r16(isa.AB), imm16(0xFFFF)}, []byte{0x18, 0xFF, 0xFF}},
		{"ld 0x1234, h", "ld", []isa.Kind{isa.Addr16, isa.R8}, []isa.Arg{addr16(0x1234), r8(isa.H)}, []byte{0x27, 0x34, 0x12}},
		{"inc ab", "inc", []isa.Kind{isa.R16}, []isa.Arg{r16(isa.AB)}, []byte{0x38}},
		{"dec a", "dec", []isa.Kind{isa.R8}, []isa.Arg{r8(isa.A)}, []byte{0x40}},
		{"push h", "push", []isa.Kind{isa.R8}, []isa.Arg{r8(isa.H)}, []byte{0xD7}},
		{"pop a", "pop", []isa.Kind{isa.R8}, []isa.Arg{r8(isa.A)}, []byte{0xE0}},

		// Specifier byte: first operand in the low nibble, second in the high.
		{"ld a, e", "ld", []isa.Kind{isa.R8, isa.R8}, []isa.Arg{r8(isa.A), r8(isa.E)}, []byte{0x1E, 0x40}},
		{"ld cd, sp", "ld", []isa.Kind{isa.R16, isa.R16}, []isa.Arg{r16(isa.CD), r16(isa.SP)}, []byte{0x1E, 0xC9}},
		{"ld a, (cd)", "ld", []isa.Kind{isa.R8, isa.Ind}, []isa.Arg{r8(isa.A), ind(isa.CD)}, []byte{0x1D, 0x90}},
		{"ld (cd), a", "ld", []isa.Kind{isa.Ind, isa.R8}, []isa.Arg{ind(isa.CD), r8(isa.A)}, []byte{0x28, 0x09}},
		{"ld c, (ef+0x01)", "ld", []isa.Kind{isa.R8, isa.Idx}, []isa.Arg{r8(isa.C), idx(isa.EF, 0x01)}, []byte{0x1F, 0xA2, 0x01}},
		{"ld (ef+0x0A), d", "ld", []isa.Kind{isa.Idx, isa.R8}, []isa.Arg{idx(isa.EF, 0x0A), r8(isa.D)}, []byte{0x2F, 0x3A, 0x0A}},

		// Single-register byte.
		{"ld (sp), 0x07", "ld", []isa.Kind{isa.Ind, isa.Imm8}, []isa.Arg{ind(isa.SP), imm8(0x07)}, []byte{0x29, 0x0C, 0x07}},
		{"inc (cd)", "inc", []isa.Kind{isa.Ind}, []isa.Arg{ind(isa.CD)}, []byte{0x3D, 0x09}},

		// Values only, 16-bit ones low byte first.
		{"inc (0xC000)", "inc", []isa.Kind{isa.Abs}, []isa.Arg{abs(0xC000)}, []byte{0x3E, 0x00, 0xC0}},
		{"jmp 0x1234", "jmp", []isa.Kind{isa.Addr16}, []isa.Arg{addr16(0x1234)}, []byte{0xF7, 0x34, 0x12}},
		{"bra 0xFD", "bra", []isa.Kind{isa.Rel8}, []isa.Arg{rel8(0xFD)}, []byte{0xF0, 0xFD}},
		{"trap 0x3F", "trap", []isa.Kind{isa.Trap}, []isa.Arg{trap(0x3F)}, []byte{0xF9, 0x3F}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in := isa.Inst{Def: form(t, tt.mnemonic, tt.kinds...), Args: tt.args}
			got, err := isa.Encode(in)
			if err != nil {
				t.Fatalf("Encode: %v", err)
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("Encode = % X, want % X", got, tt.want)
			}

			// And back: Decode gives the same instruction.
			back, n, err := isa.Decode(got)
			if err != nil {
				t.Fatalf("Decode(% X): %v", got, err)
			}
			if n != len(got) || back.Def != in.Def || !slices.Equal(back.Args, in.Args) {
				t.Errorf("Decode(% X) = %+v, %d; want %+v, %d", got, back, n, in, len(got))
			}
		})
	}
}

func TestEncodeErrors(t *testing.T) {
	t.Parallel()
	ldRN := []isa.Kind{isa.R8, isa.Imm8}
	ldRR16 := []isa.Kind{isa.R16, isa.R16}
	ldRInd := []isa.Kind{isa.R8, isa.Ind}
	ldRIdx := []isa.Kind{isa.R8, isa.Idx}
	tests := []struct {
		name     string
		mnemonic string // "" for a nil Def
		kinds    []isa.Kind
		args     []isa.Arg
	}{
		{"nil Def", "", nil, nil},

		{"too few operands", "ld", ldRN, []isa.Arg{r8(isa.A)}},
		{"too many operands", "halt", nil, []isa.Arg{r8(isa.A)}},
		{"wrong kind", "ld", ldRN, []isa.Arg{r16(isa.AB), imm8(0x01)}},
		{"kinds swapped", "ld", ldRN, []isa.Arg{imm8(0x01), r8(isa.A)}},

		{"R8 given sp", "ld", ldRN, []isa.Arg{{Kind: isa.R8, Reg: isa.SP}, imm8(0x01)}},
		{"R16 given a", "ld", ldRR16, []isa.Arg{{Kind: isa.R16, Reg: isa.A}, r16(isa.CD)}},
		{"R16 given undefined 0xD", "ld", ldRR16, []isa.Arg{{Kind: isa.R16, Reg: 0xD}, r16(isa.CD)}},
		{"Ind given a", "ld", ldRInd, []isa.Arg{r8(isa.B), {Kind: isa.Ind, Reg: isa.A}}},
		{"Idx given a", "ld", ldRIdx, []isa.Arg{r8(isa.B), {Kind: isa.Idx, Reg: isa.A}}},

		{"Imm8 0x100", "ld", ldRN, []isa.Arg{r8(isa.A), imm8(0x100)}},
		{"Rel8 0x100", "bra", []isa.Kind{isa.Rel8}, []isa.Arg{rel8(0x100)}},
		{"Pair given sp", "push", []isa.Kind{isa.Pair}, []isa.Arg{{Kind: isa.Pair, Reg: isa.SP}}},
		{"Idx offset 0x100", "ld", ldRIdx, []isa.Arg{r8(isa.B), idx(isa.CD, 0x100)}},
		{"Trap 0x40", "trap", []isa.Kind{isa.Trap}, []isa.Arg{trap(0x40)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var in isa.Inst
			if tt.mnemonic != "" {
				in = isa.Inst{Def: form(t, tt.mnemonic, tt.kinds...), Args: tt.args}
			}
			got, err := isa.Encode(in)
			if !errors.Is(err, isa.ErrIllegal) {
				t.Fatalf("Encode(%+v) error = %v, want ErrIllegal", in, err)
			}
			if got != nil {
				t.Errorf("on error, want nil bytes, got % X", got)
			}
		})
	}
}

// TestEncodeErrorText pins the message for a value out of range: the same
// text Decode gives for the same bytes.
func TestEncodeErrorText(t *testing.T) {
	t.Parallel()
	in := isa.Inst{Def: form(t, "trap", isa.Trap), Args: []isa.Arg{trap(0x40)}}
	_, err := isa.Encode(in)
	if want := "trap: illegal operand 0x40"; err == nil || err.Error() != want {
		t.Errorf("Encode error = %v, want %q", err, want)
	}
}

// TestEncodeDecodeEveryTwoBytePrefix proves Encode undoes Decode: every
// instruction Decode reads from a two-byte prefix encodes back to its bytes.
func TestEncodeDecodeEveryTwoBytePrefix(t *testing.T) {
	t.Parallel()
	decoded := 0
	for op := range 256 {
		for b1 := range 256 {
			b := []byte{byte(op), byte(b1), 0x34, 0x12} // padded: no form is truncated
			if checkReencodes(t, b) {
				decoded++
			}
		}
	}
	if decoded == 0 {
		t.Error("nothing decoded: the sweep checked nothing")
	}
}

func FuzzEncodeDecode(f *testing.F) {
	for _, seed := range [][]byte{
		{0x00},
		{0x17, 0xFF},
		{0x1C, 0x00, 0x02},
		{0x1E, 0xC9},
		{0x1F, 0xA2, 0x01},
		{0x2F, 0x3A, 0x0A},
		{0x29, 0x0C, 0x07},
		{0xF0, 0xFD},
		{0xF9, 0x3F},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		checkReencodes(t, b)
	})
}

// checkReencodes decodes b and, if it is an instruction, checks that
// Encode gives back exactly its bytes. It reports whether b decoded.
func checkReencodes(t *testing.T, b []byte) bool {
	t.Helper()
	in, n, err := isa.Decode(b)
	if err != nil {
		return false
	}
	got, err := isa.Encode(in)
	if err != nil {
		t.Errorf("Decode(% X) = %+v, but Encode: %v", b, in, err)
		return true
	}
	if !bytes.Equal(got, b[:n]) {
		t.Errorf("% X → %+v → % X", b[:n], in, got)
	}
	return true
}

// TestDefArgsReturnsACopy checks that a caller can't reach the table
// through Args: changing the returned slice leaves the form alone.
func TestDefArgsReturnsACopy(t *testing.T) {
	t.Parallel()
	d := form(t, "ld", isa.R8, isa.Imm8)
	args := d.Args()
	args[0] = isa.Abs
	if got := d.Args(); got[0] != isa.R8 {
		t.Errorf("Args()[0] = %d after the caller changed its copy, want R8", got[0])
	}
}

// TestEncodeRejectsDefsNotInTheTable checks that Encode only takes the
// table's own forms: a zero Def would otherwise encode as halt (0x00).
func TestEncodeRejectsDefsNotInTheTable(t *testing.T) {
	t.Parallel()
	cp := *form(t, "nop") // a copy of a real form, not the form itself
	for name, d := range map[string]*isa.Def{
		"zero Def":       {},
		"copy of a form": &cp,
	} {
		got, err := isa.Encode(isa.Inst{Def: d})
		if !errors.Is(err, isa.ErrIllegal) || got != nil {
			t.Errorf("%s: Encode = % X, %v; want nil, ErrIllegal", name, got, err)
		}
	}
}
