package asm

import (
	"testing"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    shape
		wantErr bool
	}{
		{"a", "a", shapeReg8, false},
		{"ab", "ab", shapeReg16, false},
		{"0x05", "0x05", shapeImm, false},
		{"(cd)", "(cd)", shapeIndirect, false},
		{"(sp+0x02)", "(sp+0x02)", shapeIndexed, false},
		{"sp", "sp", shapeReg16, false},
		{"(gh)", "(gh)", shapeIndirect, false},
		{"e,", "e,", shapeInvalid, false},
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
