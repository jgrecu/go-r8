package main

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTemp(t *testing.T, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunWritesSourceToStdout(t *testing.T) {
	t.Parallel()
	bin := writeTemp(t, "prog.bin", []byte{0x10, 0x03, 0x40, 0xF2, 0xFD, 0x00})
	var stdout bytes.Buffer
	if err := run([]string{"-o", "-", bin}, &stdout); err != nil {
		t.Fatal(err)
	}
	if want := "ld a, 0x03\ndec a\nbne 0xFD\nhalt\n"; stdout.String() != want {
		t.Errorf("want %q, got %q", want, stdout.String())
	}
}

func TestRunWritesSourceToFile(t *testing.T) {
	t.Parallel()
	bin := writeTemp(t, "prog.bin", []byte{0x30, 0x00})
	out := filepath.Join(t.TempDir(), "prog.src")
	var stdout bytes.Buffer
	if err := run([]string{"-o", out, bin}, &stdout); err != nil {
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
	err := run([]string{"-o", "-", bin}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("want an error for opcode 0x02, got nil")
	}
	if !strings.Contains(err.Error(), "byte 1: unknown opcode 0x02") {
		t.Errorf("want position and opcode in the error, got %v", err)
	}
}

func TestRunRequiresOneInputFile(t *testing.T) {
	t.Parallel()
	if err := run(nil, &bytes.Buffer{}); err == nil {
		t.Error("want usage error, got nil")
	}
}

func TestRunRejectsTwoPositionalArgs(t *testing.T) {
	t.Parallel()
	err := run([]string{"a.bin", "b.bin"}, &bytes.Buffer{})
	if want := "usage: disassembler [-o output] program.bin"; err == nil || err.Error() != want {
		t.Errorf("want %q, got %v", want, err)
	}
}

func TestRunRejectsBadFlag(t *testing.T) {
	t.Parallel()
	err := run([]string{"-bogus", "prog.bin"}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("want an error for an undefined flag, got nil")
	}
	if !strings.Contains(err.Error(), "flag provided but not defined: -bogus") {
		t.Errorf("want a flag error, got %v", err)
	}
}

func TestRunMissingInputFile(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "missing.bin")
	if err := run([]string{"-o", "-", missing}, &bytes.Buffer{}); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("want fs.ErrNotExist, got %v", err)
	}
}

func TestRunCannotWriteToNonexistentDirectory(t *testing.T) {
	t.Parallel()
	bin := writeTemp(t, "prog.bin", []byte{0x00})
	out := filepath.Join(t.TempDir(), "nope", "prog.src")
	if err := run([]string{"-o", out, bin}, &bytes.Buffer{}); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("want fs.ErrNotExist, got %v", err)
	}
}
