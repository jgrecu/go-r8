package asm

import (
	"testing"
)

func TestMemOperand(t *testing.T) {
	tests := []struct {
		name       string
		op         string
		wantReg    string
		wantOffset byte
		wantErr    bool
	}{
		{"(cd)", "(cd)", "cd", 0, false},
		{"(sp+0x01)", "(sp+0x01)", "sp", 1, false},
		{"(gh+0xFF)", "(gh+0xFF)", "gh", 0xFF, false},
		{"(a)", "(a)", "", 0, true},
		{"(cd+0x100)", "(cd+0x100)", "", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotReg, gotOffset, err := memOperand(tt.op)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if gotReg != tt.wantReg || gotOffset != tt.wantOffset {
				t.Errorf("got reg: %#v, offset:%#v, want reg: %#v, offset: %#v", gotReg, gotOffset, tt.wantReg, tt.wantOffset)
			}
		})
	}
}
