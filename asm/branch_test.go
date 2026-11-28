package asm

import (
	"bytes"
	"testing"
)

func TestEncodeBranch(t *testing.T) {
	tests := []struct {
		name    string
		mn      string
		ops     []string
		addr    int
		labels  map[string]int
		final   bool
		want    []byte
		wantErr bool
	}{
		{"too far", "bra", []string{"far"}, 0, map[string]int{"far": 300}, true, nil, true},
		{"just fits", "bra", []string{"x"}, 0, map[string]int{"x": 129}, true, []byte{0xF0, 0x7F}, false},
		{"back just fits", "bra", []string{"x"}, 126, map[string]int{"x": 0}, true, []byte{0xF0, 0x80}, false},
		{"raw ignores addr", "bra", []string{"0x02"}, 40, nil, true, []byte{0xF0, 0x02}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := encodeBranch(tt.mn, tt.ops, tt.addr, tt.labels, tt.final)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("got % X, want % X", got, tt.want)
			}
		})
	}
}
