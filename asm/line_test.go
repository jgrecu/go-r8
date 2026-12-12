package asm

import (
	"slices"
	"testing"
)

func TestParseLine(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		want    sourceLine
		wantErr bool
	}{
		{"ld r, N", "ld e, 0x09", sourceLine{Mnemonic: "ld", Operands: []string{"e", "0x09"}}, false},
		{"ld a, e", "ld a, e", sourceLine{Mnemonic: "ld", Operands: []string{"a", "e"}}, false},
		{"ld a , e", "ld a , e", sourceLine{Mnemonic: "ld", Operands: []string{"a", "e"}}, false},
		{" ld a , e ", " ld a , e ", sourceLine{Mnemonic: "ld", Operands: []string{"a", "e"}}, false},
		{"ld a,e", "ld a,e", sourceLine{Mnemonic: "ld", Operands: []string{"a", "e"}}, false},
		{"ld b,(sp+0x02)", "ld b,(sp+0x02)", sourceLine{Mnemonic: "ld", Operands: []string{"b", "(sp+0x02)"}}, false},
		{"loop: ld a, e", "loop: ld a, e", sourceLine{Label: "loop", Mnemonic: "ld", Operands: []string{"a", "e"}}, false},
		{"loop:", "loop:", sourceLine{Label: "loop"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseLine(tt.src)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if got.Label != tt.want.Label || got.Mnemonic != tt.want.Mnemonic || !slices.Equal(got.Operands, tt.want.Operands) {
				t.Errorf("got %#v, want %#v", got, tt.want)
			}
		})
	}
}
