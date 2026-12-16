package isa

import (
	"fmt"
	"strings"
	"testing"
)

// manualSize is the Bytes column of each implemented opcode, copied from
// the instruction pages of the R8 Programmer's Manual, not from the code.
var manualSize = map[byte]int{
	0x00: 1, // halt
	0x01: 1, // nop
	0x07: 1, // ret

	0x10: 2, 0x11: 2, 0x12: 2, 0x13: 2, 0x14: 2, 0x15: 2, 0x16: 2, 0x17: 2, // ld R, N
	0x18: 3, 0x19: 3, 0x1A: 3, 0x1B: 3, 0x1C: 3, // ld RR, NN (sp at 1C)
	0x1D: 2, // ld R, (RR)
	0x1E: 2, // ld R1, R2
	0x1F: 3, // ld R, (RR+N)

	0x20: 3, 0x21: 3, 0x22: 3, 0x23: 3, 0x24: 3, 0x25: 3, 0x26: 3, 0x27: 3, // ld NN, R
	0x28: 2, // ld (RR), R
	0x29: 3, // ld (RR), N
	0x2F: 3, // ld (RR+N), R

	0x30: 1, 0x31: 1, 0x32: 1, 0x33: 1, 0x34: 1, 0x35: 1, 0x36: 1, 0x37: 1, // inc R
	0x38: 1, 0x39: 1, 0x3A: 1, 0x3B: 1, 0x3C: 1, // inc RR (sp at 3C)
	0x3D: 2, // inc (RR)
	0x3E: 3, // inc (NN)

	0x40: 1, 0x41: 1, 0x42: 1, 0x43: 1, 0x44: 1, 0x45: 1, 0x46: 1, 0x47: 1, // dec R
	0x48: 1, 0x49: 1, 0x4A: 1, 0x4B: 1, 0x4C: 1, // dec RR (sp at 4C)
	0x4D: 2, // dec (RR)
	0x4E: 3, // dec (NN)

	0xD0: 1, 0xD1: 1, 0xD2: 1, 0xD3: 1, 0xD4: 1, 0xD5: 1, 0xD6: 1, 0xD7: 1, // push R
	0xD8: 1, 0xD9: 1, 0xDA: 1, 0xDB: 1, // push RR (p. 46); not DC, that's push ps (p. 48)
	0xE0: 1, 0xE1: 1, 0xE2: 1, 0xE3: 1, 0xE4: 1, 0xE5: 1, 0xE6: 1, 0xE7: 1, // pop R
	0xE8: 1, 0xE9: 1, 0xEA: 1, 0xEB: 1, // pop RR (p. 47)
	0xF8: 3,                                                       // call NN
	0xF0: 2, 0xF1: 2, 0xF2: 2, 0xF3: 2, 0xF4: 2, 0xF5: 2, 0xF6: 2, // bra … bpl

	0xF7: 3, // jmp NN
	0xF9: 2, // trap T
}

// TestSize checks every opcode against the manual: each implemented one
// has forms of the manual's size, and no other opcode has any.
func TestSize(t *testing.T) {
	t.Parallel()
	for op := range 256 {
		forms := byOp[op]
		want, ok := manualSize[byte(op)]
		if !ok {
			if len(forms) != 0 {
				t.Errorf("0x%02X: not in the manual table, but has %d forms", op, len(forms))
			}
			continue
		}
		if len(forms) == 0 {
			t.Errorf("0x%02X: no forms, want size %d", op, want)
		}
		for _, d := range forms {
			if got := d.Size(); got != want {
				t.Errorf("0x%02X %s %v: Size() = %d, want %d", op, d.mnemonic, d.args, got, want)
			}
		}
	}
}

// TestFormsPerOpcode pins which opcodes are ambiguous until their operands
// are read: only ld R1, R2 (0x1E), which has an 8-bit and a 16-bit form.
func TestFormsPerOpcode(t *testing.T) {
	t.Parallel()
	for op := range 256 {
		want := 0
		if _, ok := manualSize[byte(op)]; ok {
			want = 1
		}
		if op == 0x1E {
			want = 2
		}
		if got := len(byOp[op]); got != want {
			t.Errorf("0x%02X: %d forms, want %d", op, got, want)
		}
	}
}

// TestOpRegRanges checks which opcodes each OpReg row fills: one per
// register its kind allows, at Op + register ID.
func TestOpRegRanges(t *testing.T) {
	t.Parallel()
	tests := []struct {
		mnemonic string
		args     []Kind
		first    byte
		last     byte
	}{
		{"ld", []Kind{R8, Imm8}, 0x10, 0x17},
		{"ld", []Kind{R16, Imm16}, 0x18, 0x1C},
		{"ld", []Kind{Addr16, R8}, 0x20, 0x27},
		{"inc", []Kind{R8}, 0x30, 0x37},
		{"inc", []Kind{R16}, 0x38, 0x3C},
		{"dec", []Kind{R8}, 0x40, 0x47},
		{"dec", []Kind{R16}, 0x48, 0x4C},
		{"push", []Kind{R8}, 0xD0, 0xD7},
		{"push", []Kind{Pair}, 0xD8, 0xDB},
		{"pop", []Kind{R8}, 0xE0, 0xE7},
		{"pop", []Kind{Pair}, 0xE8, 0xEB},
	}
	for _, tt := range tests {
		for op := tt.first; op <= tt.last; op++ {
			if !hasForm(byOp[op], tt.mnemonic, tt.args) {
				t.Errorf("0x%02X: want %s %v", op, tt.mnemonic, tt.args)
			}
		}
	}
}

// TestBranchOpcodes checks the seven branches, one opcode each.
func TestBranchOpcodes(t *testing.T) {
	t.Parallel()
	for i, mn := range []string{"bra", "beq", "bne", "bcs", "bcc", "bmi", "bpl"} {
		op := 0xF0 + i
		if !hasForm(byOp[op], mn, []Kind{Rel8}) {
			t.Errorf("0x%02X: want %s [Rel8]", op, mn)
		}
	}
}

// TestTableRows checks that each row's encoding fits its operands.
func TestTableRows(t *testing.T) {
	t.Parallel()
	for _, d := range defs {
		regs := 0 // operands that carry a register ID
		for _, k := range d.args {
			switch k {
			case R8, R16, Pair, Ind, Idx:
				regs++
			}
		}
		var want int
		switch d.enc {
		case Implied:
			want = 0
		case OpReg, RegByte:
			want = 1
		case SpecByte:
			want = 2
		default:
			t.Errorf("%s %v: unknown Enc %d", d.mnemonic, d.args, d.enc)
			continue
		}
		if regs != want {
			t.Errorf("%s %v: Enc %d with %d register operands, want %d", d.mnemonic, d.args, d.enc, regs, want)
		}
		if d.enc == OpReg && !hasRegKind(d.args) {
			t.Errorf("%s %v: OpReg needs an R8 or R16 operand to put in the opcode", d.mnemonic, d.args)
		}
		if d.mnemonic == "" || d.mnemonic != strings.ToLower(d.mnemonic) {
			t.Errorf("0x%02X: mnemonic %q must be non-empty lowercase", d.op, d.mnemonic)
		}
	}
}

// TestTableNoDuplicateRows checks that no two rows describe the same form.
func TestTableNoDuplicateRows(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for _, d := range defs {
		key := d.mnemonic + " " + fmt.Sprint(d.args)
		if seen[key] {
			t.Errorf("duplicate row %s", key)
		}
		seen[key] = true
	}
}

func hasForm(forms []*Def, mnemonic string, args []Kind) bool {
	for _, d := range forms {
		if d.mnemonic == mnemonic && fmt.Sprint(d.args) == fmt.Sprint(args) {
			return true
		}
	}
	return false
}

func hasRegKind(args []Kind) bool {
	for _, k := range args {
		if k == R8 || k == R16 || k == Pair {
			return true
		}
	}
	return false
}
