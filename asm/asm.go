// Package asm assembles and disassembles R8 code.
package asm

import (
	"errors"
	"fmt"
	"strings"
)

// ErrUnknownMnemonic means a line names an instruction the R8 doesn't have.
var ErrUnknownMnemonic = errors.New("unknown mnemonic")

// Assemble turns R8 assembly source into machine code, starting at
// address 0. It reads the source twice: the first pass records label
// addresses, the second encodes with them. Errors start with the line
// number, such as `line 3: bne: unknown label "lop"`.
func Assemble(src string) ([]byte, error) {
	labels := map[string]int{}
	if _, err := assemble(src, labels, false); err != nil { // pass 1: fills labels
		return nil, err
	}
	return assemble(src, labels, true) // pass 2: labels must exist
}

func assemble(src string, labels map[string]int, final bool) ([]byte, error) {
	var out []byte

	for i, text := range strings.Split(src, "\n") {
		if strings.TrimSpace(text) == "" {
			continue
		}

		line, err := parseLine(text) // also cuts the comment
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}

		if line.Label != "" {
			if _, dup := labels[line.Label]; dup && !final {
				return nil, fmt.Errorf("line %d: label %q defined twice", i+1, line.Label)
			}
			labels[line.Label] = len(out)
		}
		if line.Mnemonic == "" {
			continue
		}

		var b []byte
		if line.Mnemonic == "data" { // a directive, not an instruction
			b, err = encodeData(line.Operands)
		} else {
			b, err = encode(line, len(out), labels, final)
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}

		out = append(out, b...)
	}

	return out, nil
}
