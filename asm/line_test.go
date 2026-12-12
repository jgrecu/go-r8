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

		// Comments: parseLine cuts them, but not inside a string.
		{"comment after code", "ld a, 0x01 ; load", sourceLine{Mnemonic: "ld", Operands: []string{"a", "0x01"}}, false},
		{"only a comment", "; header", sourceLine{}, false},
		{"label then comment", "loop: ; top", sourceLine{Label: "loop"}, false},
		{"; in a string", `data "a;b" ; comment`, sourceLine{Mnemonic: "data", Operands: []string{`"a;b"`}}, false},

		// Operands: split on commas outside strings only.
		{", in a string", `data "Hello, World", 0x0A`, sourceLine{Mnemonic: "data", Operands: []string{`"Hello, World"`, "0x0A"}}, false},
		{"spaces kept inside a string", `data "  x  " ,  0x01  `, sourceLine{Mnemonic: "data", Operands: []string{`"  x  "`, "0x01"}}, false},
		{"empty string", `data "", 0x00`, sourceLine{Mnemonic: "data", Operands: []string{`""`, "0x00"}}, false},
		{"two strings", `data "a", "b"`, sourceLine{Mnemonic: "data", Operands: []string{`"a"`, `"b"`}}, false},

		// Labels: only a single word before the first colon.
		{": in a string is not a label", `data "x:y"`, sourceLine{Mnemonic: "data", Operands: []string{`"x:y"`}}, false},
		{"label, then : in a string", `msg: data "x:y", 0x00`, sourceLine{Label: "msg", Mnemonic: "data", Operands: []string{`"x:y"`, "0x00"}}, false},
		{"label with no space", `msg:data 0x01`, sourceLine{Label: "msg", Mnemonic: "data", Operands: []string{"0x01"}}, false},

		// An unterminated string runs to the end of the line, ; and , included;
		// encodeData reports it.
		{"unterminated string", `data "abc`, sourceLine{Mnemonic: "data", Operands: []string{`"abc`}}, false},
		{"unterminated string, ; and ,", `data "a, b ; c`, sourceLine{Mnemonic: "data", Operands: []string{`"a, b ; c`}}, false},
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
