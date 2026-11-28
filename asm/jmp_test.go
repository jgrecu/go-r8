package asm

import (
	"bytes"
	"testing"
)

func TestEncodeJmp(t *testing.T) {
	tests := []struct {
		name    string
		ops     []string
		labels  map[string]int
		final   bool
		want    []byte
		wantErr bool
	}{
		{"number", []string{"0x1234"}, nil, true, []byte{0xF7, 0x34, 0x12}, false},
		{"known label", []string{"end"}, map[string]int{"end": 6}, true, []byte{0xF7, 0x06, 0x00}, false},
		{"unknown label, pass 1", []string{"nowhere"}, map[string]int{}, false, []byte{0xF7, 0x00, 0x00}, false},
		{"unknown label, pass 2", []string{"nowhere"}, map[string]int{}, true, nil, true},
		{"address too big", []string{"0x10000"}, nil, true, nil, true},
		{"no operand", nil, nil, true, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := encodeJmp(tt.ops, tt.labels, tt.final)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("got % X, want % X", got, tt.want)
			}
		})
	}
}
