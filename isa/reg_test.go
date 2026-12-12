package isa_test

import (
	"testing"

	"github.com/jgrecu/go-r8/isa"
)

// regs is every valid register, with its manual ID (p. 15) and name.
var regs = []struct {
	reg               isa.Reg
	id                byte
	name              string
	is8, isPair, is16 bool
}{
	{isa.A, 0x0, "a", true, false, false},
	{isa.B, 0x1, "b", true, false, false},
	{isa.C, 0x2, "c", true, false, false},
	{isa.D, 0x3, "d", true, false, false},
	{isa.E, 0x4, "e", true, false, false},
	{isa.F, 0x5, "f", true, false, false},
	{isa.G, 0x6, "g", true, false, false},
	{isa.H, 0x7, "h", true, false, false},
	{isa.AB, 0x8, "ab", false, true, true},
	{isa.CD, 0x9, "cd", false, true, true},
	{isa.EF, 0xA, "ef", false, true, true},
	{isa.GH, 0xB, "gh", false, true, true},
	{isa.SP, 0xC, "sp", false, false, true}, // 16-bit, but not a pair
}

func TestRegIDs(t *testing.T) {
	t.Parallel()
	for _, tt := range regs {
		if got := byte(tt.reg); got != tt.id {
			t.Errorf("%s: ID = 0x%X, want 0x%X", tt.name, got, tt.id)
		}
	}
}

func TestRegString(t *testing.T) {
	t.Parallel()
	for _, tt := range regs {
		if got := tt.reg.String(); got != tt.name {
			t.Errorf("Reg(0x%X).String() = %q, want %q", tt.id, got, tt.name)
		}
	}
}

func TestRegKinds(t *testing.T) {
	t.Parallel()
	for _, tt := range regs {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if !tt.reg.Valid() {
				t.Error("Valid() = false, want true")
			}
			if got := tt.reg.Is8(); got != tt.is8 {
				t.Errorf("Is8() = %v, want %v", got, tt.is8)
			}
			if got := tt.reg.IsPair(); got != tt.isPair {
				t.Errorf("IsPair() = %v, want %v", got, tt.isPair)
			}
			if got := tt.reg.Is16(); got != tt.is16 {
				t.Errorf("Is16() = %v, want %v", got, tt.is16)
			}
		})
	}
}

// IDs 0xD–0xF fit in a specifier nibble but name no register (p. 15).
func TestRegInvalid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		reg  isa.Reg
		want string
	}{
		{0xD, "Reg(0xD)"},
		{0xE, "Reg(0xE)"},
		{0xF, "Reg(0xF)"},
		{0xFF, "Reg(0xFF)"}, // a whole byte, as cpu reads from a RegByte operand
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			t.Parallel()
			if tt.reg.Valid() {
				t.Error("Valid() = true, want false")
			}
			if tt.reg.Is8() || tt.reg.IsPair() || tt.reg.Is16() {
				t.Errorf("Is8/IsPair/Is16 = %v/%v/%v, want all false",
					tt.reg.Is8(), tt.reg.IsPair(), tt.reg.Is16())
			}
			if got := tt.reg.String(); got != tt.want { // must not panic
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseRegRoundTrip(t *testing.T) {
	t.Parallel()
	for _, tt := range regs {
		got, ok := isa.ParseReg(tt.reg.String())
		if !ok || got != tt.reg {
			t.Errorf("ParseReg(%q) = %v, %v, want %v, true", tt.name, got, ok, tt.reg)
		}
	}
}

func TestParseRegRejects(t *testing.T) {
	t.Parallel()
	for _, s := range []string{
		"",
		"z",
		"A",  // case-sensitive, like asm's old regID map
		"Sp", // mixed case too
		" a", // no trimming: asm trims operands before parsing
		"(cd)",
		"Reg(0xD)", // String's form for an invalid ID is not a name
	} {
		if r, ok := isa.ParseReg(s); ok {
			t.Errorf("ParseReg(%q) = %v, true, want false", s, r)
		}
	}
}
