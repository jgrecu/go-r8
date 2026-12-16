package main

import (
	"bufio"
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jgrecu/go-r8/asm"
	"github.com/jgrecu/go-r8/cpu"
)

func writeProgram(t *testing.T, program []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "prog.bin")
	if err := os.WriteFile(path, program, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// rest is the status line's registers after A. No test here touches b–h,
// so they're always zero.
const rest = "B: 00  C: 00  D: 00  E: 00  F: 00  G: 00  H: 00  "

func TestRunStepsOncePerInputLineAndShowsFinalState(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, []byte{0x10, 7, 0x30, 0x00}) // ld a, 7 / inc a / halt
	var out bytes.Buffer
	if err := run([]string{bin}, strings.NewReader("\n\n\n\n\n"), &out); err != nil {
		t.Fatal(err)
	}
	want := `CPU state: PC: 0000  A: 00  ` + rest + `PS: --------  Next op: LD A, 0x07` +
		`CPU state: PC: 0002  A: 07  ` + rest + `PS: --------  Next op: INC A` +
		`CPU state: PC: 0003  A: 08  ` + rest + `PS: --------  Next op: HALT` +
		`CPU state: PC: 0004  A: 08  ` + rest + `PS: --------  Next op: halted` + "\n"
	if out.String() != want {
		t.Errorf("want:\n%s\ngot:\n%s", want, out.String())
	}
}

func TestRunShowsFlags(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, []byte{0x10, 0x00, 0x10, 0x80, 0x00})
	var out bytes.Buffer
	if err := run([]string{bin}, strings.NewReader("\n\n\n"), &out); err != nil {
		t.Fatal(err)
	}
	want := `CPU state: PC: 0000  A: 00  ` + rest + `PS: --------  Next op: LD A, 0x00` +
		`CPU state: PC: 0002  A: 00  ` + rest + `PS: ------Z-  Next op: LD A, 0x80` +
		`CPU state: PC: 0004  A: 80  ` + rest + `PS: N-------  Next op: HALT` +
		`CPU state: PC: 0005  A: 80  ` + rest + `PS: N-------  Next op: halted` + "\n"
	if out.String() != want {
		t.Errorf("want:\n%s\ngot:\n%s", want, out.String())
	}
}

func TestRunShowsTrapOutput(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, []byte{0x10, 0x48, 0xF9, 0x20, 0x00}) // ld a, 'H' / trap 0x20 / halt
	var out bytes.Buffer
	if err := run([]string{bin}, strings.NewReader("\n\n\n\n"), &out); err != nil {
		t.Fatal(err)
	}
	want := `CPU state: PC: 0000  A: 00  ` + rest + `PS: --------  Next op: LD A, 0x48` +
		`CPU state: PC: 0002  A: 48  ` + rest + `PS: --------  Next op: TRAP 0x20` +
		`H` + // what the trap printed
		`CPU state: PC: 0004  A: 48  ` + rest + `PS: --------  Next op: HALT` +
		`CPU state: PC: 0005  A: 48  ` + rest + `PS: --------  Next op: halted` + "\n"
	if out.String() != want {
		t.Errorf("want:\n%s\ngot:\n%s", want, out.String())
	}
}

func TestRunStopsWhenInputEnds(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, []byte{0x30, 0x30, 0x00})
	var out bytes.Buffer
	if err := run([]string{bin}, strings.NewReader("\n"), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `CPU state: PC: 0001  A: 01  `+rest+`PS: --------  Next op: INC A`) {
		t.Errorf("want state after one step, got:\n%s", out.String())
	}
}

func TestRunReturnsIllegalInstructionError(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, []byte{0xFF})
	err := run([]string{bin}, strings.NewReader("\n"), &bytes.Buffer{})
	if _, ok := errors.AsType[*cpu.IllegalInstructionError](err); !ok {
		t.Errorf("want *IllegalInstructionError, got %v", err)
	}
}

func TestRunGoPrintsOnlyTrapOutput(t *testing.T) {
	t.Parallel()
	// ld a, 'H' / trap 0x20 / ld a, 'i' / trap 0x20 / halt
	bin := writeProgram(t, []byte{0x10, 0x48, 0xF9, 0x20, 0x10, 0x69, 0xF9, 0x20, 0x00})
	var out bytes.Buffer
	if err := run([]string{"-go", bin}, strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Hi" {
		t.Errorf("want %q, got %q", "Hi", out.String())
	}
}

func TestRunGoDoesNotReadInput(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, []byte{0x30, 0x00}) // inc a / halt
	in := strings.NewReader("\n")
	if err := run([]string{"-go", bin}, in, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if in.Len() != 1 {
		t.Errorf("want input left unread, %d of 1 bytes remain", in.Len())
	}
}

func TestRunGoReturnsIllegalInstructionError(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, []byte{0x30, 0xFF}) // inc a / illegal
	err := run([]string{"-go", bin}, strings.NewReader(""), &bytes.Buffer{})
	if _, ok := errors.AsType[*cpu.IllegalInstructionError](err); !ok {
		t.Errorf("want *IllegalInstructionError, got %v", err)
	}
}

func TestRunUsageErrors(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, []byte{0x00})
	for name, args := range map[string][]string{
		"no file":       {"-go"},
		"two files":     {"-go", bin, bin},
		"unknown flag":  {"-fast", bin},
		"flag after it": {bin, "-go"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			if err := run(args, strings.NewReader(""), &out); err == nil {
				t.Error("want usage error, got nil")
			}
			if out.Len() != 0 {
				t.Errorf("want nothing written to out, got %q", out.String())
			}
		})
	}
}

func TestRunRequiresOneProgramFile(t *testing.T) {
	t.Parallel()
	if err := run(nil, strings.NewReader(""), &bytes.Buffer{}); err == nil {
		t.Error("want usage error, got nil")
	}
}

func TestRunMissingProgramFile(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "missing.bin")
	if err := run([]string{missing}, strings.NewReader(""), &bytes.Buffer{}); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("want fs.ErrNotExist, got %v", err)
	}
}

func TestRunProgramTooLarge(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, bytes.Repeat([]byte{0x01}, 65535))
	err := run([]string{bin}, strings.NewReader(""), &bytes.Buffer{})
	if !errors.Is(err, cpu.ErrProgramTooLarge) {
		t.Errorf("want ErrProgramTooLarge, got %v", err)
	}
}

func TestRunEmptyProgramShowsOneStatusLine(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, nil)
	var out bytes.Buffer
	if err := run([]string{bin}, strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
	want := "CPU state: PC: 0000  A: 00  " + rest + "PS: --------  Next op: HALT\n"
	if out.String() != want {
		t.Errorf("want %q, got %q", want, out.String())
	}
}

func TestRunShowsUnknownOpcodeInStatus(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, []byte{0xFF})
	var out bytes.Buffer
	if err := run([]string{bin}, strings.NewReader(""), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Next op: ???") {
		t.Errorf("want status with an unknown opcode, got:\n%s", out.String())
	}
}

// TestRunPropagatesScannerError feeds a line longer than the scanner's
// limit, which is the one scanner error reachable through run's input.
func TestRunPropagatesScannerError(t *testing.T) {
	t.Parallel()
	bin := writeProgram(t, []byte{0x01})
	longLine := strings.Repeat("x", 70000) // over bufio.MaxScanTokenSize
	if err := run([]string{bin}, strings.NewReader(longLine), &bytes.Buffer{}); !errors.Is(err, bufio.ErrTooLong) {
		t.Errorf("want bufio.ErrTooLong, got %v", err)
	}
}

func TestFlags(t *testing.T) {
	t.Parallel()
	tests := []struct {
		ps   byte
		want string
	}{
		{0, "--------"},
		{cpu.FlagZ, "------Z-"},
		{cpu.FlagN | cpu.FlagC, "N------C"},
		{cpu.FlagZ | cpu.FlagC, "------ZC"},
		{0xFF, "N-----ZC"}, // bits 6–2 have no letter
	}
	for _, tt := range tests {
		if got := flags(tt.ps); got != tt.want {
			t.Errorf("flags(%08b) = %q, want %q", tt.ps, got, tt.want)
		}
	}
}

func TestNext(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		pc   uint16
		mem  map[uint16]byte // address -> byte; everything else is 00
		want string
	}{
		{"no operand", 0x0000, map[uint16]byte{0x0000: 0x30}, "INC A"},
		{"unknown opcode", 0x0000, map[uint16]byte{0x0000: 0xFF}, "???"},
		{"ld at last byte", 0xFFFF, map[uint16]byte{0xFFFF: 0x10, 0x0000: 0x05}, "LD A, 0x05"},
		{"jmp at second-last byte", 0xFFFE, map[uint16]byte{0xFFFE: 0xF7, 0xFFFF: 0x34, 0x0000: 0x12}, "JMP 0x1234"},
		{"jmp at last byte", 0xFFFF, map[uint16]byte{0xFFFF: 0xF7, 0x0000: 0xCD, 0x0001: 0xAB}, "JMP 0xABCD"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c cpu.CPU
			c.PC = tt.pc
			for addr, b := range tt.mem {
				c.Memory[addr] = b
			}
			if got := next(&c); got != tt.want {
				t.Errorf("next() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRunGoExamples assembles each program in examples/ and runs it.
// hello.asm: data, a label pointing at it, ld a, (cd) setting Z, beq and
// trap 0x20 together. call.asm: the same loop as a subroutine, called twice.
func TestRunGoExamples(t *testing.T) {
	t.Parallel()
	tests := []struct {
		file string
		want string
	}{
		{"hello.asm", "Hello, World\n"},
		{"call.asm", "Hello\nGoodbye\n"},
	}
	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			t.Parallel()
			src, err := os.ReadFile(filepath.Join("..", "..", "examples", tt.file))
			if err != nil {
				t.Fatal(err)
			}
			program, err := asm.Assemble(string(src))
			if err != nil {
				t.Fatalf("assemble: %v", err)
			}
			var out bytes.Buffer
			if err := run([]string{"-go", writeProgram(t, program)}, strings.NewReader(""), &out); err != nil {
				t.Fatal(err)
			}
			if out.String() != tt.want {
				t.Errorf("want %q, got %q", tt.want, out.String())
			}
		})
	}
}
