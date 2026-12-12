package asm

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// encodeData returns the bytes of a data directive's values (manual
// p. 57), in order. A value is a hex constant, a byte for 1-2 digits or
// a little-endian word for 3-4 (our choice), or a "…" string of ASCII
// characters with no escapes (our choice: the manual shows none).
func encodeData(ops []string) ([]byte, error) {
	if len(ops) == 0 {
		return nil, errors.New("data: needs at least one value")
	}
	var out []byte
	for _, op := range ops {
		var b []byte
		var err error
		if strings.HasPrefix(op, `"`) {
			b, err = dataString(op)
		} else {
			b, err = dataConst(op)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	return out, nil
}

// dataString returns the bytes of a "…" string operand.
func dataString(op string) ([]byte, error) {
	body := op[1:]
	end := strings.IndexByte(body, '"')
	if end < 0 {
		return nil, errors.New("data: unterminated string")
	}
	if end != len(body)-1 { // text after the closing quote, or a quote inside
		return nil, fmt.Errorf("data: bad value %q", op)
	}
	body = body[:end]
	for _, r := range body {
		if r > 0x7F {
			return nil, fmt.Errorf("data: non-ASCII character %q", r)
		}
	}
	return []byte(body), nil
}

// dataConst returns the bytes of a hex constant: 0x and 1-4 digits.
func dataConst(op string) ([]byte, error) {
	digits, ok := strings.CutPrefix(op, "0x")
	if !ok {
		digits, ok = strings.CutPrefix(op, "0X")
	}
	// Check the digits here: strconv would also take a sign or _.
	if !ok || len(digits) == 0 || len(digits) > 4 || strings.Trim(digits, "0123456789abcdefABCDEF") != "" {
		return nil, fmt.Errorf("data: bad value %q", op)
	}
	v, err := strconv.ParseUint(digits, 16, 16)
	if err != nil { // unreachable: 1-4 hex digits always fit
		return nil, fmt.Errorf("data: bad value %q: %w", op, err)
	}
	if len(digits) <= 2 {
		return []byte{byte(v)}, nil
	}
	return []byte{byte(v), byte(v >> 8)}, nil // little-endian
}
