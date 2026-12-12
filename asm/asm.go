// Package asm assembles and disassembles R8 code.

package asm

import (
	"errors"
	"fmt"
	"strings"
)

var ErrUnknownMnemonic = errors.New("unknown mnemonic")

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

		code, _, _ := strings.Cut(text, ";") // cut out comments
		line, err := parseLine(code)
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
		switch line.Mnemonic {
		case "halt":
			b, err = encodeNoOperands(line.Mnemonic, 0x00, line.Operands)
		case "nop":
			b, err = encodeNoOperands(line.Mnemonic, 0x01, line.Operands)
		case "inc":
			b, err = encodeIncDec(line.Mnemonic, 0x30, line.Operands)
		case "dec":
			b, err = encodeIncDec(line.Mnemonic, 0x40, line.Operands)
		case "ld":
			b, err = encodeLd(line.Operands)
		case "jmp":
			b, err = encodeJmp(line.Operands, labels, final)
		case "bra", "beq", "bne", "bcs", "bcc", "bmi", "bpl":
			b, err = encodeBranch(line.Mnemonic, line.Operands, len(out), labels, final)
		case "trap":
			b, err = encodeTrap(line.Operands)
		case "push":
			b, err = encodePushPop(line.Mnemonic, 0xD0, line.Operands)
		case "pop":
			b, err = encodePushPop(line.Mnemonic, 0xE0, line.Operands)
		default:
			err = fmt.Errorf("%w %q", ErrUnknownMnemonic, line.Mnemonic)
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}

		out = append(out, b...)
	}

	return out, nil
}
