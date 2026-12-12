package asm

import (
	"bytes"
	"testing"
)

// TestEncodeData covers the data directive (manual p. 57): hex constants
// give a byte or a little-endian word, chosen by the number of hex digits
// (1-2 or 3-4, our choice), and strings give their ASCII bytes, with no
// escapes (our choice: the manual shows none).
func TestEncodeData(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		ops  []string
		want []byte
	}{
		// The manual's examples.
		{"manual: byte", []string{"0xFF"}, []byte{0xFF}},
		{"manual: word", []string{"0xCAFE"}, []byte{0xFE, 0xCA}},
		{"manual: string and byte", []string{`"hello"`, "0x0A"}, []byte{0x68, 0x65, 0x6C, 0x6C, 0x6F, 0x0A}},
		{"manual: READY_MSG", []string{"0x15", `" bytes free. Ready."`, "0x0A", "0x0A"},
			append(append([]byte{0x15}, " bytes free. Ready."...), 0x0A, 0x0A)},

		// Width comes from the number of hex digits, not the value.
		{"1 digit is a byte", []string{"0xA"}, []byte{0x0A}},
		{"2 digits is a byte", []string{"0x0A"}, []byte{0x0A}},
		{"3 digits is a word", []string{"0x00A"}, []byte{0x0A, 0x00}},
		{"4 digits is a word", []string{"0x000A"}, []byte{0x0A, 0x00}},
		{"small word", []string{"0x00FF"}, []byte{0xFF, 0x00}},
		{"zero byte", []string{"0x00"}, []byte{0x00}},
		{"lowercase digits", []string{"0xcafe"}, []byte{0xFE, 0xCA}},
		{"0X prefix, like instruction operands", []string{"0X1F"}, []byte{0x1F}},

		// Strings.
		{"empty string", []string{`""`}, nil},
		{"empty string then a byte", []string{`""`, "0x00"}, []byte{0x00}},
		{"comma and semicolon are characters", []string{`"a, b; c"`}, []byte("a, b; c")},
		{"colon is a character", []string{`"x:y"`}, []byte("x:y")},
		{"spaces kept", []string{`"  x  "`}, []byte("  x  ")},
		{"no escapes: backslash n is two bytes", []string{`"\n"`}, []byte{0x5C, 0x6E}},
		{"control characters and DEL are ASCII", []string{"\"\t\x7F\""}, []byte{0x09, 0x7F}},
		{"zero-terminated", []string{`"Hello, World"`, "0x0A", "0x00"}, append([]byte("Hello, World"), 0x0A, 0x00)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := encodeData(tt.ops)
			if err != nil {
				t.Fatalf("encodeData(%q): %v", tt.ops, err)
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("encodeData(%q) = % X, want % X", tt.ops, got, tt.want)
			}
		})
	}
}

// TestEncodeDataErrors pins each error's text. Assemble adds "line N: ".
func TestEncodeDataErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		ops  []string
		want string
	}{
		{"no values", nil, "data: needs at least one value"},
		{"unterminated string", []string{`"abc`}, "data: unterminated string"},
		{"unterminated, just a quote", []string{`"`}, "data: unterminated string"},
		{"text after the closing quote", []string{`"abc" 0x01`}, `data: bad value "\"abc\" 0x01"`},
		{"quote inside a string", []string{`"a"b"`}, `data: bad value "\"a\"b\""`},
		{"non-ASCII", []string{`"é"`}, "data: non-ASCII character 'é'"},
		{"five hex digits", []string{"0x12345"}, `data: bad value "0x12345"`},
		{"no hex digits", []string{"0x"}, `data: bad value "0x"`},
		{"not hex", []string{"0xGG"}, `data: bad value "0xGG"`},
		{"decimal", []string{"10"}, `data: bad value "10"`},
		{"negative", []string{"-0x01"}, `data: bad value "-0x01"`},
		{"sign after the prefix", []string{"0x+1"}, `data: bad value "0x+1"`},
		{"label", []string{"msg"}, `data: bad value "msg"`},
		{"empty value from a trailing comma", []string{"0x01", ""}, `data: bad value ""`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := encodeData(tt.ops)
			if err == nil || err.Error() != tt.want {
				t.Errorf("encodeData(%q) = % X, %v; want error %q", tt.ops, got, err, tt.want)
			}
			if got != nil {
				t.Errorf("encodeData(%q) returned bytes % X with an error", tt.ops, got)
			}
		})
	}
}

// TestAssembleData checks data inside a program: labels point at its
// first byte, it moves the addresses after it, and errors get the line.
func TestAssembleData(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		src     string
		want    []byte
		wantErr string
	}{
		{"data alone", "data 0xFF, 0xCAFE", []byte{0xFF, 0xFE, 0xCA}, ""},
		{"label on the data line", "ld cd, msg\nhalt\nmsg: data \"hi\", 0x00",
			[]byte{0x19, 0x04, 0x00, 0x00, 0x68, 0x69, 0x00}, ""},
		{"label on its own line", "jmp end\nmsg:\ndata \"ab\"\nend: halt",
			[]byte{0xF7, 0x05, 0x00, 0x61, 0x62, 0x00}, ""},
		{"comment after data", `data "a;b" ; c`, []byte{0x61, 0x3B, 0x62}, ""},
		{"error has the line number", "nop\ndata \"abc", nil, "line 2: data: unterminated string"},
		{"empty data line", "data", nil, "line 1: data: needs at least one value"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Assemble(tt.src)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Errorf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Assemble: %v", err)
			}
			if !bytes.Equal(got, tt.want) {
				t.Errorf("Assemble = % X, want % X", got, tt.want)
			}
		})
	}
}
