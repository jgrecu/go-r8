package cpu

import (
	"errors"
	"fmt"
	"io"

	"github.com/jgrecu/go-r8/isa"
)

// Opcode | Text    | Size | Effect                | Done
// 01     | nop     | 1    | nothing               | yes
// 00     | halt    | 1    | Halted = true; then Step does nothing | yes
// 10–17  | ld R, N | 2    | R[op-0x10] = N; set Z, N; C untouched | yes
// 30–37  | inc R   | 1    | R[op-0x30]++ (wraps); set Z, N; C untouched | yes
// 40–47  | dec R   | 1    | R[op-0x40]-- (wraps); set Z, N; C untouched | yes
// 38–3B  | inc RR  | 1    | pair(op-0x30)+1 (wraps at 0xFFFF); set Z, N via setZN16 (N = bit 15: our choice, manual silent); C untouched | yes
// 48–4B  | dec RR  | 1    | pair(op-0x40)-1 (wraps at 0x0000); set Z, N via setZN16 (N = bit 15: our choice, manual silent); C untouched | yes
// 18–1B  | ld RR, NN | 3  | setPair(op-0x10, NN), NN low byte first; set Z, N via setZN16 (N = bit 15: our choice, manual silent); C untouched | yes
// 1C     | ld sp, NN | 3  | SP = NN, low byte first; set Z, N via setZN16 (N = bit 15: our choice, manual silent; follows the opcode table, not "SP does not affect flags": our choice); C untouched | yes
// 3C     | inc sp    | 1  | SP++ (wraps); set Z, N via setZN16 (N = bit 15: our choice, manual silent; follows the opcode table, not "SP does not affect flags": our choice); C untouched | yes
// 4C     | dec sp    | 1  | SP-- (wraps); set Z, N via setZN16 (N = bit 15: our choice, manual silent; follows the opcode table, not "SP does not affect flags": our choice); C untouched | yes
// F7     | jmp NN    | 3  | PC = NN (low byte first); no PC += 3; flags untouched | yes
// F0     | bra D     | 2  | PC += 2, then PC += signed D; flags untouched | yes
// F1     | beq D     | 2  | branch if Z set; flags untouched | yes
// F2     | bne D     | 2  | branch if Z clear; flags untouched | yes
// F3     | bcs D     | 2  | branch if C set; flags untouched | yes
// F4     | bcc D     | 2  | branch if C clear; flags untouched | yes
// F5     | bmi D     | 2  | branch if N set; flags untouched | yes
// F6     | bpl D     | 2  | branch if N clear; flags untouched | yes
// other  | illegal   | -  | return *IllegalInstructionError{op, PC}; PC unchanged (stands in for the manual's trap: our choice) | yes
// 1E     | ld R1, R2 | 2  | spec: source = left digit, target = right digit; both a–h: copy byte, setZN; both 16-bit (ab–gh, or sp: our choice): copy, setZN16; anything else (mixed sizes, D–F) → IllegalInstructionError, PC unchanged | yes
// 1D     | ld R, (RR) | 2 | spec: left = pointer (ab–gh, or sp: our choice), right = target a–h; R = Memory[pointer]; set Z, N; C untouched; anything else → IllegalInstructionError, PC unchanged | yes
// 28     | ld (RR), R | 2 | spec: left = source a–h, right = pointer (ab–gh, or sp: our choice); Memory[pointer] = R; flags untouched; anything else → IllegalInstructionError, PC unchanged | yes
// 1F     | ld R, (RR+N) | 3 | spec as 1D; byte 2 = offset N, unsigned 0–255 (our choice); R = Memory[pointer+N], address wraps past FFFF (our choice); set Z, N; C untouched; anything else → IllegalInstructionError, PC unchanged | yes
// 2F     | ld (RR+N), R | 3 | spec as 28; byte 2 = offset N, unsigned 0–255 (our choice); Memory[pointer+N] = R, address wraps past FFFF (our choice); flags untouched; anything else → IllegalInstructionError, PC unchanged | yes
// 20–27  | ld NN, R | 3 | Memory[NN] = R[op-0x20], NN low byte first; flags untouched; no illegal forms | yes
// 29     | ld (RR), N | 3 | spec: left digit 0, right = pointer (ab–gh, or sp: our choice); byte 2 = N; Memory[pointer] = N; flags untouched; anything else → IllegalInstructionError, PC unchanged | yes
// 3D     | inc (RR) | 2 | spec: left digit 0, right = pointer (ab–gh, or sp: our choice); Memory[pointer]++ (wraps); set Z, N; C untouched; anything else → IllegalInstructionError, PC unchanged | yes
// 4D     | dec (RR) | 2 | spec as 3D; Memory[pointer]-- (wraps 00 → FF); set Z, N; C untouched; anything else → IllegalInstructionError, PC unchanged | yes
// 3E     | inc (NN) | 3 | Memory[NN]++ (wraps), NN low byte first; set Z, N; C untouched; no illegal forms | yes
// 4E     | dec (NN) | 3 | Memory[NN]-- (wraps), NN low byte first; set Z, N; C untouched; no illegal forms | yes
// F9     | trap T | 2 | T == 0x20: write a to Out, nil Out discards (our choice: emulator is the OS); T > 0x3F: IllegalInstructionError; other T: UnhandledTrapError (our choice: no trap table yet); PC unchanged on error; flags untouched | yes
// D0–D7  | push r | 1 | box at SP = r, then SP−1 (SP points at the next free box, p. 8); SP wraps 0x0000→0xFFFF (no bounds check, p. 9); flags untouched | yes
// E0–E7  | pop r  | 1 | SP+1, then r = box at SP (push in reverse); SP wraps 0xFFFF→0x0000 (no bounds check, p. 9); flags untouched (p. 47) | yes

// Flag bits in PS.
const (
	FlagC byte = 1 << 0 // 0x01, carry
	FlagZ byte = 1 << 1 // 0x02, zero
	FlagN byte = 1 << 7 // 0x80, negative: bit 7
)

// CPU is the state of an R8 processor.
type CPU struct {
	PC     uint16      // address of the next byte to run
	Memory [65536]byte // 64 KiB
	R      [8]byte     // a..h, indexed by register ID
	PS     byte        // flags, see FlagC/FlagZ/FlagN
	SP     uint16      // stack pointer, ID 0xC; zero on reset
	Halted bool        // true once halt has run
	Out    io.Writer   // where trap 0x20 sends characters; nil = discard (our choice)
}

// IllegalInstructionError reports an undefined opcode and the address it was
// fetched from.
type IllegalInstructionError struct {
	Opcode byte
	PC     uint16
}

// UnhandledTrapError reports a valid trap code that the emulator doesn't
// handle yet (there's no trap table yet: our choice).
type UnhandledTrapError struct {
	Code byte
	PC   uint16
}

func (e *UnhandledTrapError) Error() string {
	return fmt.Sprintf("unhandled trap 0x%02X at PC=0x%04X", e.Code, e.PC)
}

func (e *IllegalInstructionError) Error() string {
	return fmt.Sprintf("illegal instruction: 0x%02X at PC=0x%04X", e.Opcode, e.PC)
}

// Step runs the one instruction at PC.
func (c *CPU) Step() error {
	if c.Halted {
		return nil
	}

	op := c.Memory[c.PC]
	switch op {
	case 0x01: // nop
		c.PC++
	case 0x00: // halt
		c.PC++
		c.Halted = true
	case 0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17: // ld R, N
		c.R[op-0x10] = c.Memory[c.PC+1]
		c.setZN(c.R[op-0x10])
		c.PC += 2
	case 0x30, 0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37: // inc R
		c.R[op-0x30]++
		c.setZN(c.R[op-0x30])
		c.PC++
	case 0x40, 0x41, 0x42, 0x43, 0x44, 0x45, 0x46, 0x47: // dec R
		c.R[op-0x40]--
		c.setZN(c.R[op-0x40])
		c.PC++
	case 0x38, 0x39, 0x3A, 0x3B: // inc RR
		r := isa.Reg(op - 0x30)
		v := c.pair(r) + 1
		c.setPair(r, v)
		c.setZN16(v)
		c.PC++
	case 0x48, 0x49, 0x4A, 0x4B: // dec RR
		r := isa.Reg(op - 0x40)
		v := c.pair(r) - 1
		c.setPair(r, v)
		c.setZN16(v)
		c.PC++
	case 0x18, 0x19, 0x1A, 0x1B: // ld RR, NN
		v := c.word(c.PC + 1)
		c.setPair(isa.Reg(op-0x10), v)
		c.setZN16(v)
		c.PC += 3
	case 0x1C: // ld sp, NN
		v := c.word(c.PC + 1)
		c.SP = v
		c.setZN16(v)
		c.PC += 3
	case 0x3C: // inc sp
		c.SP++
		c.setZN16(c.SP)
		c.PC++
	case 0x4C: // dec sp
		c.SP--
		c.setZN16(c.SP)
		c.PC++
	case 0xF7: // jmp NN
		c.PC = c.word(c.PC + 1)
	case 0xF8: // call NN
		target := c.word(c.PC + 1)       // read NN first, low byte first like jmp
		back := c.PC + 3                 // the instruction after the call
		c.Memory[c.SP] = byte(back >> 8) // high byte first (our choice, like push RR)
		c.SP--
		c.Memory[c.SP] = byte(back) // low byte: ends at SP+1, as on p. 43
		c.SP--
		c.PC = target
	case 0x07: // ret: the reverse of call
		c.PC = c.word(c.SP + 1) // SP+1 low byte, SP+2 high byte
		c.SP += 2               // drop the two bytes
	case 0xF0: // bra
		c.branch(true)
	case 0xF1: // beq: Z on
		c.branch(c.flag(FlagZ))
	case 0xF2: // bne: Z off
		c.branch(!c.flag(FlagZ))
	case 0xF3: // bcs: C on
		c.branch(c.flag(FlagC))
	case 0xF4: // bcc: C off
		c.branch(!c.flag(FlagC))
	case 0xF5: // bmi: N on
		c.branch(c.flag(FlagN))
	case 0xF6: // bpl: N off
		c.branch(!c.flag(FlagN))
	case 0x1E: // ld R1, R2
		spec := c.Memory[c.PC+1]
		src, dst := isa.Reg(spec>>4), isa.Reg(spec&0x0F)
		switch {
		case src.Is8() && dst.Is8():
			c.R[dst] = c.R[src]
			c.setZN(c.R[dst])
		case src.Is16() && dst.Is16():
			v := c.reg16(src)
			c.setReg16(dst, v)
			c.setZN16(v)
		default: // mixed sizes, D–F
			return &IllegalInstructionError{Opcode: op, PC: c.PC}
		}
		c.PC += 2
	case 0x1D: // ld R, (RR)
		spec := c.Memory[c.PC+1]
		src, dst := isa.Reg(spec>>4), isa.Reg(spec&0x0F)
		switch {
		case src.Is16() && dst.Is8():
			c.R[dst] = c.Memory[c.reg16(src)] // the byte AT the address in src
			c.setZN(c.R[dst])
		default: // 8-bit pointer, 16-bit target, D–F
			return &IllegalInstructionError{Opcode: op, PC: c.PC}
		}
		c.PC += 2
	case 0x28: // ld (RR), R
		spec := c.Memory[c.PC+1]
		src, dst := isa.Reg(spec>>4), isa.Reg(spec&0x0F)
		switch {
		case src.Is8() && dst.Is16():
			c.Memory[c.reg16(dst)] = c.R[src] // write AT the address in dst
		default: // 16-bit source, 8-bit pointer, D–F
			return &IllegalInstructionError{Opcode: op, PC: c.PC}
		}
		c.PC += 2
	case 0x1F: // ld R, (RR+N)
		spec := c.Memory[c.PC+1]
		off := c.Memory[c.PC+2]
		src, dst := isa.Reg(spec>>4), isa.Reg(spec&0x0F)
		switch {
		case src.Is16() && dst.Is8():
			addr := c.reg16(src) + uint16(off) // unsigned offset; wraps past FFFF
			c.R[dst] = c.Memory[addr]
			c.setZN(c.R[dst])
		default: // 8-bit pointer, 16-bit target, D–F
			return &IllegalInstructionError{Opcode: op, PC: c.PC}
		}
		c.PC += 3
	case 0x2F: // ld (RR+N), R
		spec := c.Memory[c.PC+1]
		off := c.Memory[c.PC+2]
		src, dst := isa.Reg(spec>>4), isa.Reg(spec&0x0F)
		switch {
		case src.Is8() && dst.Is16():
			addr := c.reg16(dst) + uint16(off) // unsigned offset; wraps past FFFF
			c.Memory[addr] = c.R[src]          // write AT pointer+offset
		default: // 16-bit source, 8-bit pointer, D–F
			return &IllegalInstructionError{Opcode: op, PC: c.PC}
		}
		c.PC += 3
	case 0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27: // ld NN, R
		addr := c.word(c.PC + 1)      // NN, low byte first
		c.Memory[addr] = c.R[op-0x20] // the register is in the opcode
		c.PC += 3
	case 0x29: // ld (RR), N
		ptr := isa.Reg(c.Memory[c.PC+1])
		switch {
		case ptr.Is16(): // whole byte 08–0C: left digit 0, pointer a pair or sp
			c.Memory[c.reg16(ptr)] = c.Memory[c.PC+2] // N goes AT the address
		default: // 8-bit pointer, nonzero left digit, D–F
			return &IllegalInstructionError{Opcode: op, PC: c.PC}
		}
		c.PC += 3
	case 0x3D: // inc (RR)
		ptr := isa.Reg(c.Memory[c.PC+1])
		switch {
		case ptr.Is16(): // whole byte 08–0C, same rule as 29
			addr := c.reg16(ptr)
			c.Memory[addr]++ // the box, not the pointer; wraps FF → 00
			c.setZN(c.Memory[addr])
		default: // 8-bit pointer, nonzero left digit, D–F
			return &IllegalInstructionError{Opcode: op, PC: c.PC}
		}
		c.PC += 2
	case 0x4D: // dec (RR)
		ptr := isa.Reg(c.Memory[c.PC+1])
		switch {
		case ptr.Is16(): // whole byte 08–0C, same rule as 29 and 3D
			addr := c.reg16(ptr)
			c.Memory[addr]-- // the box, not the pointer; wraps 00 → FF
			c.setZN(c.Memory[addr])
		default: // 8-bit pointer, nonzero left digit, D–F
			return &IllegalInstructionError{Opcode: op, PC: c.PC}
		}
		c.PC += 2
	case 0x3E: // inc (NN)
		addr := c.word(c.PC + 1) // NN, low byte first
		c.Memory[addr]++
		c.setZN(c.Memory[addr])
		c.PC += 3
	case 0x4E: // dec (NN)
		addr := c.word(c.PC + 1) // NN, low byte first
		c.Memory[addr]--
		c.setZN(c.Memory[addr])
		c.PC += 3
	case 0xF9: // trap T
		code := c.Memory[c.PC+1]
		switch {
		case code == 0x20: // putchar: the emulator is the OS (our choice)
			if c.Out != nil {
				if _, err := c.Out.Write([]byte{c.R[isa.A]}); err != nil {
					return err
				}
			}
		case code > 0x3F: // manual: invalid trap code → illegal instruction
			return &IllegalInstructionError{Opcode: op, PC: c.PC}
		default: // valid code, but no trap table yet
			return &UnhandledTrapError{Code: code, PC: c.PC}
		}
		c.PC += 2
	case 0xD0, 0xD1, 0xD2, 0xD3, 0xD4, 0xD5, 0xD6, 0xD7: // push r
		c.Memory[c.SP] = c.R[op-0xD0] // write at the next free box
		c.SP--                        // the box below is now the next free one
		c.PC++
	case 0xD8, 0xD9, 0xDA, 0xDB: // push RR (our choice: high byte first, so SP+1 holds the low byte, as in p. 43's call frame)
		hi := (op - 0xD8) * 2    // ab → a, cd → c, ef → e, gh → g
		c.Memory[c.SP] = c.R[hi] // like push a: the high byte
		c.SP--
		c.Memory[c.SP] = c.R[hi+1] // like push b: the low byte
		c.SP--
		c.PC++
	case 0xE0, 0xE1, 0xE2, 0xE3, 0xE4, 0xE5, 0xE6, 0xE7: // pop r
		c.SP++                        // move up to the last value pushed
		c.R[op-0xE0] = c.Memory[c.SP] // the register receives it
		c.PC++
	case 0xE8, 0xE9, 0xEA, 0xEB: // pop RR: reverse of push RR, so the low byte comes off first
		hi := (op - 0xE8) * 2 // ab → a, cd → c, ef → e, gh → g
		c.SP++
		c.R[hi+1] = c.Memory[c.SP] // like pop b: the low byte
		c.SP++
		c.R[hi] = c.Memory[c.SP] // like pop a: the high byte
		c.PC++
	default:
		return &IllegalInstructionError{Opcode: op, PC: c.PC}
	}
	return nil
}

// Run calls Step until the CPU halts or Step returns an error.
func (c *CPU) Run() error {
	for !c.Halted {
		if err := c.Step(); err != nil {
			return err
		}
	}
	return nil
}

// ErrStepLimit means Run stopped before the CPU halted.
var ErrStepLimit = errors.New("step limit reached before halt")

// RunN calls Step until the CPU halts, Step fails, or max steps have run.
func (c *CPU) RunN(max int) error {
	for range max {
		if c.Halted {
			return nil
		}
		if err := c.Step(); err != nil {
			return err
		}
	}
	if c.Halted {
		return nil
	}
	return ErrStepLimit
}

// setZN sets Z and N from a result, leaving the other flags alone.
// Z: the result is zero. N: bit 7 is on, which for a byte means v >= 0x80.
func (c *CPU) setZN(v byte) {
	c.setFlag(FlagZ, v == 0)
	c.setFlag(FlagN, v >= 0x80)
}

// setZN16 sets Z and N from a 16-bit result, leaving the other flags alone.
// Z: v == 0. N: bit 15, which means v >= 0x8000. The manual only defines N
// for bit 7, so bit 15 is our choice for 16-bit results.
func (c *CPU) setZN16(v uint16) {
	c.setFlag(FlagZ, v == 0)
	c.setFlag(FlagN, v >= 0x8000)
}

// flag reports whether flag f is on in PS.
func (c *CPU) flag(f byte) bool {
	return c.PS&f != 0
}

// setFlag turns flag f on (on == true) or off (on == false).
// Every other flag is left alone.
func (c *CPU) setFlag(f byte, on bool) {
	if on {
		c.PS |= f // add f
	} else {
		c.PS &^= f // remove f
	}
}

// pair returns the 16-bit value of pair id (AB … GH).
// The first-named register is the high byte.
func (c *CPU) pair(id isa.Reg) uint16 {
	hi := (id - isa.AB) * 2
	return uint16(c.R[hi])<<8 | uint16(c.R[hi+1])
}

// setPair stores v into pair id: high byte first register, low byte second.
func (c *CPU) setPair(id isa.Reg, v uint16) {
	hi := (id - isa.AB) * 2
	c.R[hi] = byte(v >> 8) // high byte
	c.R[hi+1] = byte(v)    // low byte
}

// reg16 returns the value of 16-bit register id (a pair or sp).
func (c *CPU) reg16(id isa.Reg) uint16 {
	if id == isa.SP {
		return c.SP
	}
	return c.pair(id)
}

// setReg16 stores v into 16-bit register id (a pair or sp).
func (c *CPU) setReg16(id isa.Reg, v uint16) {
	if id == isa.SP {
		c.SP = v
		return
	}
	c.setPair(id, v)
}

// word reads a 16-bit value at addr, low byte first.
// addr+1 wraps to 0x0000 at the end of memory.
func (c *CPU) word(addr uint16) uint16 {
	// Read each byte on its own, rather than taking a slice
	// with binary.LittleEndian.Uint16(c.Memory[c.PC+1 : c.PC+3]).
	// With two separate reads, c.PC+1 and c.PC+2 wrap to 0 at the
	// end of memory, the way PC does. A slice that
	// crosses 0xFFFF would panic instead.
	lo := c.Memory[addr]
	hi := c.Memory[addr+1]
	return uint16(hi)<<8 | uint16(lo)
}

// branch reads the signed offset, moves PC past the 2-byte branch, and
// adds the offset only if taken. The offset counts from the next instruction.
func (c *CPU) branch(taken bool) {
	off := c.Memory[c.PC+1]
	c.PC += 2
	if taken {
		c.PC += uint16(int8(off))
	}
}

// Reset clears the registers, flags, SP and Halted, and loads PC from the
// reset vector at 0xFFFE (low byte first). Memory is left as it is: our choice.
func (c *CPU) Reset() {
	c.R = [8]byte{}
	c.PS = 0
	c.SP = 0
	c.Halted = false
	c.PC = c.word(0xFFFE)
}

// ErrProgramTooLarge is returned by LoadProgram when the program would
// overwrite the reset vector at 0xFFFE.
var ErrProgramTooLarge = errors.New("program does not fit below the reset vector")

// LoadProgram copies program into memory at addr, points the reset vector at
// addr, and resets, so the next Step runs the program's first instruction.
// If program would reach 0xFFFE, it returns ErrProgramTooLarge and changes nothing.
func (c *CPU) LoadProgram(program []byte, addr uint16) error {
	if len(program) > 0xFFFE-int(addr) {
		return fmt.Errorf("%w: %d bytes at 0x%04X", ErrProgramTooLarge, len(program), addr)
	}
	copy(c.Memory[addr:], program)
	c.Memory[0xFFFE] = byte(addr)      // low byte
	c.Memory[0xFFFF] = byte(addr >> 8) // high byte
	c.Reset()
	return nil
}
