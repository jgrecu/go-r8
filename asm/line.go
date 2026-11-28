package asm

import (
	"strings"
)

type Line struct {
	Label    string
	Mnemonic string
	Operands []string
}

func parseLine(s string) (Line, error) {
	var l Line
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
