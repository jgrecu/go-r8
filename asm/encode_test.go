package asm

import (
	"testing"

	"github.com/jgrecu/go-r8/isa"
)

// TestLabelValue covers label references: an address for a 16-bit
// operand, a signed offset for a branch, and a placeholder in pass 1.
func TestLabelValue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		kind    isa.Kind
		label   string
		next    int // address of the next instruction
		labels  map[string]int
		final   bool
		want    uint16
		wantErr bool
	}{
		// Branches: the offset counts from the next instruction.
		{"branch too far", isa.Rel8, "far", 2, map[string]int{"far": 300}, true, 0, true},
		{"branch just fits forward", isa.Rel8, "x", 2, map[string]int{"x": 129}, true, 0x7F, false},
		{"branch just fits back", isa.Rel8, "x", 128, map[string]int{"x": 0}, true, 0x80, false},
		{"branch back one too far", isa.Rel8, "x", 129, map[string]int{"x": 0}, true, 0, true},
		{"branch to itself", isa.Rel8, "x", 2, map[string]int{"x": 0}, true, 0xFE, false},
		{"branch unknown, pass 1", isa.Rel8, "nowhere", 2, map[string]int{}, false, 0, false},
		{"branch unknown, pass 2", isa.Rel8, "nowhere", 2, map[string]int{}, true, 0, true},

		// 16-bit operands: the label's address.
		{"jmp known label", isa.Addr16, "end", 3, map[string]int{"end": 6}, true, 6, false},
		{"jmp unknown, pass 1", isa.Addr16, "nowhere", 3, map[string]int{}, false, 0, false},
		{"jmp unknown, pass 2", isa.Addr16, "nowhere", 3, map[string]int{}, true, 0, true},
		{"ld RR, known label", isa.Imm16, "data", 3, map[string]int{"data": 0x0100}, true, 0x0100, false},
		{"ld RR, unknown, pass 2", isa.Imm16, "nowhere", 3, map[string]int{}, true, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := labelValue("op", tt.label, tt.kind, tt.next, tt.labels, tt.final)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("got 0x%04X, want 0x%04X", got, tt.want)
			}
		})
	}
}

// TestLabelValueUnknownText keeps the message the README shows.
func TestLabelValueUnknownText(t *testing.T) {
	t.Parallel()
	_, err := labelValue("bne", "lop", isa.Rel8, 2, map[string]int{}, true)
	if want := `bne: unknown label "lop"`; err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
}
