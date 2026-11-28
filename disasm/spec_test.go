package disasm

import "testing"

func TestSplitSpec(t *testing.T) {
	tests := []struct {
		b        byte
		to, from string
		wantErr  bool
	}{
		{0x40, "a", "e", false}, // left = from, right = to
		{0x72, "c", "h", false},
		{0xA9, "cd", "ef", false}, // pairs
		{0xC0, "a", "sp", false},  // highest valid digit
		{0xF2, "", "", true},      // bad left digit
		{0x2D, "", "", true},      // bad right digit
	}
	for _, tt := range tests {
		to, from, err := splitSpec(tt.b)
		if (err != nil) != tt.wantErr {
			t.Fatalf("0x%02X: err = %v, wantErr %v", tt.b, err, tt.wantErr)
		}
		if to != tt.to || from != tt.from {
			t.Errorf("0x%02X: got to=%q from=%q, want to=%q from=%q", tt.b, to, from, tt.to, tt.from)
		}
	}
}

func TestPairName(t *testing.T) {
	tests := []struct {
		b       byte
		want    string
		wantErr bool
	}{
		{0x07, "", true},
		{0x08, "ab", false},
		{0x0C, "sp", false},
		{0x0D, "", true},
	}
	for _, tt := range tests {
		got, err := pairName(tt.b)
		if (err != nil) != tt.wantErr {
			t.Fatalf("0x%02X: err = %v, wantErr %v", tt.b, err, tt.wantErr)
		}
		if got != tt.want {
			t.Errorf("0x%02X: got %q, want %q", tt.b, got, tt.want)
		}
	}
}
