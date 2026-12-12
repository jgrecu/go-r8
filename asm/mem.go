package asm

import (
	"fmt"
	"strconv"
	"strings"
)

// memOperand splits "(cd)" into "cd", 0 and "(sp+0x01)" into "sp", 1.
// The register must be a 16-bit pair or sp; the offset is unsigned, 0–255.
func memOperand(op string) (reg string, offset byte, err error) {
	inside := strings.TrimSuffix(strings.TrimPrefix(op, "("), ")") // "sp+0x01"
	reg, off, found := strings.Cut(inside, "+")                    // "sp", "0x01", true
	reg = strings.TrimSpace(reg)

	if classify(reg) != shapeReg16 {
		return "", 0, fmt.Errorf("%q: pointer must be ab, cd, ef, gh or sp", op)
	}
	if !found {
		return reg, 0, nil // "(cd)": no offset
	}
	v, err := strconv.ParseUint(strings.TrimSpace(off), 0, 8)
	if err != nil {
		return "", 0, fmt.Errorf("%q: bad offset: %w", op, err)
	}
	return reg, byte(v), nil
}
