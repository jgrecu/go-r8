package cpu_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jgrecu/go-r8/cpu"
	"github.com/jgrecu/go-r8/isa"
)

// TestCPUAgreesWithISA runs one Step on every opcode with every second
// byte and checks the CPU agrees with the isa table: what isa rejects,
// Step rejects as illegal; what isa decodes, Step runs, moving PC by the
// instruction's size (or to a branch or jump target).
//
// The second byte is the only one that carries registers or a trap
// code, so 256 × 256 inputs cover every legal and illegal form. Adding
// an instruction to the table without a case in Step fails here.
func TestCPUAgreesWithISA(t *testing.T) {
	t.Parallel()

	// With every register zero, any write lands below 0x0100: a pointer
	// is 0x0000, an Idx offset or an NN of 0x00b1 is at most 0xFF, and
	// push writes at SP = 0. So no instruction overwrites itself.
	const start = 0x0100
	const maxFailures = 20 // a broken Step would otherwise report thousands

	c := new(cpu.CPU) // reused: clearing 64 KiB beats allocating it 65,536 times
	failures := 0
	for op := range 256 {
		for b1 := range 256 {
			b := []byte{byte(op), byte(b1), 0x00, 0x00}
			*c = cpu.CPU{}
			if err := c.LoadProgram(b, start); err != nil {
				t.Fatal(err)
			}
			in, n, decErr := isa.Decode(b)
			stepErr := step(c)
			if msg := disagreement(c, start, in, n, decErr, stepErr); msg != "" {
				t.Errorf("% X: %s", b[:max(n, 2)], msg)
				if failures++; failures == maxFailures {
					t.Fatal("too many failures, stopping")
				}
			}
		}
	}
}

// disagreement returns why the CPU's Step and isa's Decode disagree about
// one instruction at start, or "" if they agree.
func disagreement(c *cpu.CPU, start uint16, in isa.Inst, n int, decErr, stepErr error) string {
	if decErr != nil { // isa says it isn't an instruction
		switch {
		case !isErr[*cpu.IllegalInstructionError](stepErr):
			return "isa: " + decErr.Error() + "; Step: " + errText(stepErr) + ", want IllegalInstructionError"
		case c.PC != start:
			return "illegal, but Step moved PC"
		}
		return ""
	}

	// isa decoded it: Step must run it.
	if isErr[*cpu.UnhandledTrapError](stepErr) {
		if in.Def.Mnemonic() != "trap" {
			return in.Def.Mnemonic() + ": unexpected UnhandledTrapError"
		}
		if c.PC != start {
			return "unhandled trap, but Step moved PC"
		}
		return "" // a legal code with no handler yet (our choice)
	}
	if stepErr != nil {
		return in.Def.Mnemonic() + ": isa decodes it, but Step: " + stepErr.Error()
	}
	if c.Halted != (in.Def.Mnemonic() == "halt") {
		return in.Def.Mnemonic() + ": Halted is wrong"
	}

	next := start + uint16(n)
	switch {
	case in.Def.Mnemonic() == "jmp":
		if c.PC != in.Args[0].Val {
			return "jmp: PC is not the target"
		}
	case len(in.Args) == 1 && in.Args[0].Kind == isa.Rel8: // a branch: taken or not, by the flags
		taken := next + uint16(int8(byte(in.Args[0].Val)))
		if c.PC != next && c.PC != taken {
			return in.Def.Mnemonic() + ": PC is neither the next instruction nor the target"
		}
	case in.Def.Mnemonic() == "ret":
		// The sweep starts from a cleared CPU: sp = 0, and boxes 0x0001/0x0002
		// (SP+1, SP+2) hold 00 00. So ret must return to 0x0000 and pop 2 bytes.
		if c.PC != 0x0000 || c.SP != 0x0002 {
			return fmt.Sprintf("ret: PC = 0x%04X, SP = 0x%04X, want 0x0000, 0x0002", c.PC, c.SP)
		}
	case in.Def.Mnemonic() == "call":
		// call jumps to NN, like jmp, and pushes 2 bytes from sp = 0 (wraps to 0xFFFE).
		if c.PC != in.Args[0].Val || c.SP != 0xFFFE {
			return fmt.Sprintf("call: PC = 0x%04X, SP = 0x%04X, want 0x%04X, 0xFFFE", c.PC, c.SP, in.Args[0].Val)
		}
	default:
		if c.PC != next {
			return in.Def.Mnemonic() + ": PC did not move by the instruction's size"
		}
	}
	return ""
}

// step runs c.Step, turning a panic into an error so the sweep reports
// the bytes that caused it and carries on.
func step(c *cpu.CPU) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("Step panicked: %v", r)
		}
	}()
	return c.Step()
}

// isErr reports whether err wraps an error of type E.
func isErr[E error](err error) bool {
	_, ok := errors.AsType[E](err)
	return ok
}

func errText(err error) string {
	if err == nil {
		return "nil"
	}
	return err.Error()
}
