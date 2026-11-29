package disasm

import "fmt"

// RegName is asm's regID turned around: the index is the register ID.
var RegName = []string{
	"a", "b", "c", "d", "e", "f", "g", "h", // 0–7
	"ab", "cd", "ef", "gh", "sp", // 8–C
}
var branchName = []string{"bra", "beq", "bne", "bcs", "bcc", "bmi", "bpl"}

// splitSpec reads a spec byte: source (from) in the left digit,
// target (to) in the right. It returns the two register names.
func splitSpec(b byte) (to, from string, err error) {
	f, t := b>>4, b&0x0F
	if f > 0xC || t > 0xC {
		return "", "", fmt.Errorf("bad register in spec byte 0x%02X", b)
	}
	return RegName[t], RegName[f], nil
}

// pairName returns the name of a register pair (ab, cd, ef, gh, sp)
// for a plain register-ID byte, or an error for anything else.
func pairName(b byte) (string, error) {
	if b < 0x8 || b > 0xC {
		return "", fmt.Errorf("bad register pair 0x%02X", b)
	}
	return RegName[b], nil
}

// is8 reports whether id is an 8-bit register, a–h.
func is8(id byte) bool { return id <= 0x7 }
