// Command monitor loads an R8 program and single-steps it, executing one
// instruction each time a line is read from standard input.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/jgrecu/go-r8/cpu"
	"github.com/jgrecu/go-r8/disasm"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "monitor:", err)
		os.Exit(1)
	}
}

// run loads the program named in args at address 0, then prints the CPU
// state and steps once per line read from in, until the CPU halts or in is
// exhausted.
func run(args []string, in io.Reader, out io.Writer) error {
	if len(args) != 1 {
		return errors.New("usage: monitor program.bin")
	}
	program, err := os.ReadFile(args[0])
	if err != nil {
		return err
	}
	var c cpu.CPU
	if err := c.LoadProgram(program, 0); err != nil {
		return fmt.Errorf("load %s: %w", args[0], err)
	}

	c.Out = out // trap 0x20 output goes where the status lines go

	fmt.Fprint(out, status(&c))
	scan := bufio.NewScanner(in)
	for !c.Halted && scan.Scan() {
		if err := c.Step(); err != nil {
			return err
		}
		fmt.Fprint(out, status(&c))
	}

	fmt.Fprintln(out)
	return scan.Err()
}

// status returns the monitor's one-line view of the CPU state, followed by
// the next instruction. It has no trailing newline: at a terminal, the
// user's Enter key supplies it.
func status(c *cpu.CPU) string {
	var b strings.Builder
	fmt.Fprintf(&b, "CPU state: PC: %04X  ", c.PC)
	for r, v := range c.R {
		fmt.Fprintf(&b, "%s: %02X  ", strings.ToUpper(disasm.RegName[r]), v)
	}
	fmt.Fprintf(&b, "PS: %s  Next op: %s", flags(c.PS), next(c))
	return b.String()
}

// next returns the instruction at PC, or "halted". Mnemonics and registers
// are uppercased, but numbers are not: the assembler reads "0x" but not "0X".
func next(c *cpu.CPU) string {
	if c.Halted {
		return "halted"
	}

	// Decode reads from a slice, and a slice stops at the end of memory.
	// Copy the next 3 bytes (the longest instruction) through uint16 indexes,
	// which wrap to 0x0000 the same way Step's reads do.
	var buf [3]byte
	for i := range buf {
		buf[i] = c.Memory[c.PC+uint16(i)]
	}
	text, _, err := disasm.Decode(buf[:])
	if err != nil {
		return "???"
	}
	words := strings.Fields(text)

	for i, w := range words {
		if !strings.HasPrefix(w, "0x") {
			words[i] = strings.ToUpper(w)
		}
	}
	return strings.Join(words, " ")
}

// flags returns PS as one character per bit, high bit first: the flag's
// letter if the bit is set, '-' if not. Bits 6–2 have no flag.
func flags(ps byte) string {
	b := []byte("N-----ZC")
	for i := range b {
		if ps&(0x80>>i) == 0 {
			b[i] = '-'
		}
	}
	return string(b)
}
