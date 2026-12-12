// Opcode table from the manual. One line per opcode range.
//
// Opcodes | Instruction | Size | Bytes after opcode | Done?
// 00      | halt        | 1    | none               | yes
// 01      | nop         | 1    | none               | yes
// 30–37   | inc r       | 1    | none (reg in opcode) | yes
// 40–47   | dec r       | 1    | none (reg in opcode) | yes
// 38–3C   | inc rr      | 1    | none (reg in opcode) | yes
// 48–4C   | dec rr      | 1    | none (reg in opcode) | yes
// 10–17   | ld r, N     | 2    | value              | yes
// F0–F6   | bxx         | 2    | distance (raw)     | yes
// F7      | jmp NN      | 3    | address, low byte first | yes
// 18–1C   | ld rr, NN   | 3    | value, low byte first | yes
// 1E      | ld R1, R2   | 2    | spec: left = from, right = to | yes
// 1D      | ld R, (RR)  | 2    | spec: left = from, right = to | yes
// 1F      | ld R, (RR+N) | 3   | spec, offset       | yes
// 28      | ld (RR), R  | 2    | spec: left = from, right = to | yes
// 2F      | ld (RR+N), R | 3   | spec, offset       | yes
// 20–27   | ld NN, r    | 3    | address, low byte first (reg in opcode); rule, not a manual example | yes
// 29      | ld (RR), N  | 3    | reg ID, value      | yes
// 3D      | inc (RR)    | 2    | reg ID (pair only) | yes
// 4D      | dec (RR)    | 2    | reg ID (pair only) | yes
// 3E      | inc (NN)    | 3    | address, low byte first | yes
// 4E      | dec (NN)    | 3    | address, low byte first | yes
// F9      | trap T      | 2    | trap code 0x00–0x3F; above → error (our choice, matches asm) | yes
// D0–D7   | push r      | 1    | none (reg in opcode); D8+ not yet (our choice) | yes
// E0–E7   | pop r       | 1    | none (reg in opcode); E8+ not yet (our choice) | yes

package asm

import (
	"encoding/binary"
	"fmt"
	"strings"

	"github.com/jgrecu/go-r8/isa"
)

func Disassemble(src []byte) (string, error) {
	var lines []string
	for pos := 0; pos < len(src); {
		text, size, err := Decode(src[pos:])
		if err != nil {
			return "", fmt.Errorf("byte %d: %w", pos, err)
		}
		lines = append(lines, text)
		pos += size
	}
	return strings.Join(lines, "\n"), nil
}

// Decode reads one instruction from the front of src
// and returns its text and how many bytes it used.
func Decode(src []byte) (string, int, error) {
	switch src[0] {
	case 0x00:
		return "halt", 1, nil
	case 0x01:
		return "nop", 1, nil
	case 0x30, 0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3A, 0x3B, 0x3C: // inc r/rr
		id := src[0] - 0x30
		return "inc " + isa.Reg(id).String(), 1, nil
	case 0x40, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47, 0x48, 0x49, 0x4A, 0x4B, 0x4C: // dec r/rr
		id := src[0] - 0x40
		return "dec " + isa.Reg(id).String(), 1, nil
	case 0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17: // ld r, N
		if len(src) < 2 {
			return "", 0, fmt.Errorf("ld r, N: missing value byte")
		}
		id := src[0] - 0x10
		return fmt.Sprintf("ld %s, 0x%02X", isa.Reg(id), src[1]), 2, nil
	case 0x18, 0x19, 0x1A, 0x1B, 0x1C: // ld rr, nn
		if len(src) < 3 {
			return "", 0, fmt.Errorf("ld rr, NN: needs 3 bytes")
		}
		id := src[0] - 0x10
		val := binary.LittleEndian.Uint16(src[1:3])
		return fmt.Sprintf("ld %s, 0x%04X", isa.Reg(id), val), 3, nil
	case 0x1E: // ld R1, R2
		if len(src) < 2 {
			return "", 0, fmt.Errorf("ld R1, R2: missing destination")
		}
		to, from, err := splitSpec(src[1])
		if err != nil {
			return "", 0, err
		}

		spec := src[1]
		if isa.Reg(spec>>4).Is8() != isa.Reg(spec&0x0F).Is8() {
			return "", 0, fmt.Errorf("ld R1, R2: mixed sizes in spec byte 0x%02X", spec)
		}

		return fmt.Sprintf("ld %s, %s", to, from), 2, nil
	case 0x1D: // ld R, (RR)
		if len(src) < 2 {
			return "", 0, fmt.Errorf("ld R, (RR): missing destination")
		}
		to, from, err := splitSpec(src[1])
		if err != nil {
			return "", 0, err
		}
		return fmt.Sprintf("ld %s, (%s)", to, from), 2, nil
	case 0x1F: // ld R, (RR+N)
		if len(src) < 3 {
			return "", 0, fmt.Errorf("ld R, (RR+N): missing destination")
		}
		to, from, err := splitSpec(src[1])
		if err != nil {
			return "", 0, err
		}
		return fmt.Sprintf("ld %s, (%s+0x%02X)", to, from, src[2]), 3, nil
	case 0x28: // ld (RR), R
		if len(src) < 2 {
			return "", 0, fmt.Errorf("ld (RR), R: missing destination")
		}
		to, from, err := splitSpec(src[1])
		if err != nil {
			return "", 0, err
		}
		return fmt.Sprintf("ld (%s), %s", to, from), 2, nil
	case 0x2F: // ld (RR+N), R
		if len(src) < 3 {
			return "", 0, fmt.Errorf("ld (RR+N), R: missing destination")
		}
		to, from, err := splitSpec(src[1])
		if err != nil {
			return "", 0, err
		}
		return fmt.Sprintf("ld (%s+0x%02X), %s", to, src[2], from), 3, nil
	case 0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27: // ld NN, r
		if len(src) < 3 {
			return "", 0, fmt.Errorf("ld NN, r: needs 3 bytes")
		}
		id := src[0] - 0x20
		addr := binary.LittleEndian.Uint16(src[1:3])
		return fmt.Sprintf("ld 0x%04X, %s", addr, isa.Reg(id)), 3, nil
	case 0x29: // ld (RR), N
		if len(src) < 3 {
			return "", 0, fmt.Errorf("ld (RR), N: needs 3 bytes")
		}
		name, err := pairName(src[1])
		if err != nil {
			return "", 0, err
		}
		return fmt.Sprintf("ld (%s), 0x%02X", name, src[2]), 3, nil
	case 0x3D: // inc (RR)
		if len(src) < 2 {
			return "", 0, fmt.Errorf("inc (RR): needs 2 bytes")
		}
		name, err := pairName(src[1])
		if err != nil {
			return "", 0, err
		}
		return fmt.Sprintf("inc (%s)", name), 2, nil
	case 0x4D: // dec (RR)
		if len(src) < 2 {
			return "", 0, fmt.Errorf("dec (RR): needs 2 bytes")
		}
		name, err := pairName(src[1])
		if err != nil {
			return "", 0, err
		}
		return fmt.Sprintf("dec (%s)", name), 2, nil
	case 0x3E: // inc (NN)
		if len(src) < 3 {
			return "", 0, fmt.Errorf("inc (NN): needs 3 bytes")
		}
		addr := binary.LittleEndian.Uint16(src[1:3])
		return fmt.Sprintf("inc (0x%04X)", addr), 3, nil
	case 0x4E: // dec (NN)
		if len(src) < 3 {
			return "", 0, fmt.Errorf("dec (NN): needs 3 bytes")
		}
		addr := binary.LittleEndian.Uint16(src[1:3])
		return fmt.Sprintf("dec (0x%04X)", addr), 3, nil
	case 0xF0, 0xF1, 0xF2, 0xF3, 0xF4, 0xF5, 0xF6: // branches
		if len(src) < 2 {
			return "", 0, fmt.Errorf("bxx: missing distance (raw)")
		}
		op := branchName[src[0]-0xF0]
		return fmt.Sprintf("%s 0x%02X", op, src[1]), 2, nil
	case 0xF7: // jmp
		if len(src) < 3 {
			return "", 0, fmt.Errorf("jmp NN: needs 2 bytes for address")
		}
		addr := binary.LittleEndian.Uint16(src[1:3])
		return fmt.Sprintf("%s 0x%04X", "jmp", addr), 3, nil
	case 0xF9: // trap T
		if len(src) < 2 {
			return "", 0, fmt.Errorf("trap: missing trap code")
		}
		if src[1] > 0x3F { // our choice, same limit as asm
			return "", 0, fmt.Errorf("trap: code 0x%02X out of range 0x00–0x3F", src[1])
		}
		return fmt.Sprintf("trap 0x%02X", src[1]), 2, nil
	case 0xD0, 0xD1, 0xD2, 0xD3, 0xD4, 0xD5, 0xD6, 0xD7: // push r
		return "push " + isa.Reg(src[0]-0xD0).String(), 1, nil
	case 0xE0, 0xE1, 0xE2, 0xE3, 0xE4, 0xE5, 0xE6, 0xE7: // pop r
		return "pop " + isa.Reg(src[0]-0xE0).String(), 1, nil
	}
	return "", 0, fmt.Errorf("unknown opcode 0x%02X", src[0])
}
