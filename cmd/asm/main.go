// Command asm translates R8 assembly source into machine code,
// or with -d translates machine code back into source.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/jgrecu/go-r8/asm"
)

const usage = "usage: asm [-d] [-o output] file"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "asm:", err)
		os.Exit(1)
	}
}

// run translates the file named in args and writes the result to the -o
// file, or to stdout if it is "-". Without -o, machine code goes to
// program.bin and disassembled source goes to stdout.
func run(args []string, stdout io.Writer) error {
	flags := flag.NewFlagSet("asm", flag.ContinueOnError)
	disasm := flags.Bool("d", false, "disassemble machine code into source")
	out := flags.String("o", "", `output file, or "-" for stdout (default program.bin, or stdout with -d)`)
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New(usage)
	}

	translate, dest := assemble, "program.bin"
	if *disasm {
		translate, dest = disassemble, "-"
	}
	if *out != "" {
		dest = *out
	}

	in := flags.Arg(0)
	data, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	result, err := translate(data)
	if err != nil {
		return fmt.Errorf("%s: %w", in, err)
	}
	return write(dest, result, stdout)
}

// assemble turns source text into machine code.
func assemble(src []byte) ([]byte, error) {
	return asm.Assemble(string(src))
}

// disassemble turns machine code into source text, one instruction per line.
func disassemble(code []byte) ([]byte, error) {
	text, err := asm.Disassemble(code)
	if err != nil {
		return nil, err
	}
	return []byte(text + "\n"), nil
}

// write sends data to stdout if dest is "-", and to the file dest otherwise.
func write(dest string, data []byte, stdout io.Writer) error {
	if dest == "-" {
		_, err := stdout.Write(data)
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}
