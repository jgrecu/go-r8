package asm

import (
	"testing"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    Kind
		wantErr bool
	}{
		{"a", "a", Reg8, false},
		{"ab", "ab", Reg16, false},
		{"0x05", "0x05", Imm, false},
		{"(cd)", "(cd)", Indirect, false},
		{"(sp+0x02)", "(sp+0x02)", Indexed, false},
		{"sp", "sp", Reg16, false},
		{"(gh)", "(gh)", Indirect, false},
		{"e,", "e,", Invalid, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classify(tt.src)
			if got != tt.want {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
