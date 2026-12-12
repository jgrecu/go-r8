package asm

import (
	"strings"
)

// sourceLine is one line of assembly source, split into an optional
// label, a mnemonic and its operands, with comments already removed.
type sourceLine struct {
	Label    string
	Mnemonic string
	Operands []string
}

func parseLine(s string) (sourceLine, error) {
	var l sourceLine
	s = strings.TrimSpace(s)

	if label, rest, found := strings.Cut(s, ":"); found {
		l.Label = strings.TrimSpace(label)
		s = strings.TrimSpace(rest)
	}
	if s == "" {
		return l, nil
	}

	mn, rest, _ := strings.Cut(s, " ")
	l.Mnemonic = mn
	if strings.TrimSpace(rest) == "" {
		return l, nil
	}

	for op := range strings.SplitSeq(rest, ",") {
		l.Operands = append(l.Operands, strings.TrimSpace(op))
	}

	return l, nil
}
