package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jgrecu/go-r8/asm" // CHANGED 1: new import, so the test can name asm.ErrUnknownMnemonic
)

func writeTemp(t *testing.T, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// Assembling (the default mode).

func TestRunWritesMachineCodeToStdout(t *testing.T) {
	t.Parallel()
	src := writeTemp(t, "prog.asm", []byte("ld a, 0x03\ndec a\nbne 0xFD\nhalt\n"))
	var stdout bytes.Buffer
	if err := run([]string{"-o", "-", src}, &stdout); err != nil {
		t.Fatal(err)
	}

	want := []byte{0x10, 3, 0x40, 0xF2, 0xFD, 0x00} // ld a, 3 / dec a / bne 0xFD / halt
	if !bytes.Equal(stdout.Bytes(), want) {
		t.Errorf("want %v, got %v", want, stdout.Bytes())
	}
}

func TestRunWritesMachineCodeToFile(t *testing.T) {
	t.Parallel()
	src := writeTemp(t, "prog.asm", []byte("inc a\nhalt")) // CHANGED 2: one instruction per line
	out := filepath.Join(t.TempDir(), "prog.bin")
	if err := run([]string{"-o", out, src}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{0x30, 0x00}; !bytes.Equal(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}

// Not parallel: t.Chdir changes the working directory for the whole process.
func TestRunAssemblesToProgramBinByDefault(t *testing.T) {
	src := writeTemp(t, "prog.asm", []byte("halt"))
	t.Chdir(t.TempDir())
	var stdout bytes.Buffer
	if err := run([]string{src}, &stdout); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("program.bin")
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{0x00}; !bytes.Equal(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
	if stdout.Len() != 0 {
		t.Errorf("want nothing on stdout when writing a file, got %q", stdout.Bytes())
	}
}

func TestRunReportsAssemblyErrors(t *testing.T) {
	t.Parallel()
	src := writeTemp(t, "prog.asm", []byte("foo"))
	err := run([]string{"-o", "-", src}, &bytes.Buffer{})
	if !errors.Is(err, asm.ErrUnknownMnemonic) { // CHANGED 3: your sentinel, not r8's
		t.Errorf("want ErrUnknownMnemonic, got %v", err)
	}
}

// Disassembling (-d).

func TestRunDisassemblesToStdoutByDefault(t *testing.T) {
	t.Parallel()
	bin := writeTemp(t, "prog.bin", []byte{0x10, 0x03, 0x40, 0xF2, 0xFD, 0x00})
	var stdout bytes.Buffer
	if err := run([]string{"-d", bin}, &stdout); err != nil {
		t.Fatal(err)
	}
	if want := "ld a, 0x03\ndec a\nbne 0xFD\nhalt\n"; stdout.String() != want {
		t.Errorf("want %q, got %q", want, stdout.String())
	}
}

func TestRunDisassemblesToStdoutWithDash(t *testing.T) {
	t.Parallel()
	bin := writeTemp(t, "prog.bin", []byte{0x30, 0x00})
	var stdout bytes.Buffer
	if err := run([]string{"-d", "-o", "-", bin}, &stdout); err != nil {
		t.Fatal(err)
	}
	if want := "inc a\nhalt\n"; stdout.String() != want {
		t.Errorf("want %q, got %q", want, stdout.String())
	}
}

func TestRunDisassemblesToFile(t *testing.T) {
	t.Parallel()
	bin := writeTemp(t, "prog.bin", []byte{0x30, 0x00})
	out := filepath.Join(t.TempDir(), "prog.src")
	var stdout bytes.Buffer
	if err := run([]string{"-d", "-o", out, bin}, &stdout); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if want := "inc a\nhalt\n"; string(got) != want {
		t.Errorf("want %q, got %q", want, got)
	}
	if stdout.Len() != 0 {
		t.Errorf("want nothing on stdout when writing a file, got %q", stdout.String())
	}
}

func TestRunReportsDisassemblyErrors(t *testing.T) {
	t.Parallel()
	bin := writeTemp(t, "prog.bin", []byte{0x00, 0x02})
	err := run([]string{"-d", bin}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("want an error for opcode 0x02, got nil")
	}
	if !strings.Contains(err.Error(), "byte 1: unknown opcode 0x02") {
		t.Errorf("want position and opcode in the error, got %v", err)
	}
}

// Both modes.

// modes lists the flags that select each mode (prepended to a test's args)
// and a valid one-instruction input for it.
var modes = []struct {
	name  string
	flags []string
	input []byte
}{
	{"assemble", nil, []byte("halt")},
	{"disassemble", []string{"-d"}, []byte{0x00}},
}

func TestRunRequiresOneInputFile(t *testing.T) {
	t.Parallel()
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()
			if err := run(m.flags, &bytes.Buffer{}); err == nil {
				t.Error("want usage error, got nil")
			}
		})
	}
}

func TestRunRejectsTwoPositionalArgs(t *testing.T) {
	t.Parallel()
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()
			err := run(append(m.flags, "a", "b"), &bytes.Buffer{})
			if want := "usage: asm [-d] [-o output] file"; err == nil || err.Error() != want {
				t.Errorf("want %q, got %v", want, err)
			}
		})
	}
}

func TestRunRejectsBadFlag(t *testing.T) {
	t.Parallel()
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()
			err := run(append(m.flags, "-bogus", "prog"), &bytes.Buffer{})
			if err == nil {
				t.Fatal("want an error for an undefined flag, got nil")
			}
			if !strings.Contains(err.Error(), "flag provided but not defined: -bogus") {
				t.Errorf("want a flag error, got %v", err)
			}
		})
	}
}

func TestRunMissingInputFile(t *testing.T) {
	t.Parallel()
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()
			missing := filepath.Join(t.TempDir(), "missing")
			err := run(append(m.flags, "-o", "-", missing), &bytes.Buffer{})
			if !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("want fs.ErrNotExist, got %v", err)
			}
		})
	}
}

func TestRunCannotWriteToNonexistentDirectory(t *testing.T) {
	t.Parallel()
	for _, m := range modes {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()
			in := writeTemp(t, "prog", m.input)
			out := filepath.Join(t.TempDir(), "nope", "out")
			err := run(append(m.flags, "-o", out, in), &bytes.Buffer{})
			if !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("want fs.ErrNotExist, got %v", err)
			}
		})
	}
}
