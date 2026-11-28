package asm

import "testing"

func TestSpecByte(t *testing.T) {
	tests := []struct {
		src, dst string
		want     byte
	}{
		{"b", "a", 0x10},  // ld a, b
		{"c", "d", 0x23},  // ld d, c
		{"sp", "b", 0xC1}, // ld b, (sp+0x02)
		{"cd", "h", 0x97}, // ld h, (cd+0x05)
		{"ef", "c", 0xA2}, // ld c, (ef+0x03)
	}
	for _, tt := range tests {
		if got := specByte(tt.src, tt.dst); got != tt.want {
			t.Errorf("specByte(%q, %q) = 0x%02X, want 0x%02X", tt.src, tt.dst, got, tt.want)
		}
	}
}
