package asm

import (
	"strings"
)

// sourceLine is one line of assembly source, split into an optional
// label, a mnemonic and its operands, with its comment removed.
type sourceLine struct {
	Label    string
	Mnemonic string
	Operands []string
}

// parseLine splits one line of source. A comment runs from a ; to the
// end of the line, a label is a single word before a colon, and operands
// are separated by commas. A ; or , inside a "…" string is part of the
// string; an unterminated string runs to the end of the line.
func parseLine(s string) (sourceLine, error) {
	var l sourceLine
	if i := indexOutside(s, ';'); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)

	if label, rest, found := strings.Cut(s, ":"); found && isWord(strings.TrimSpace(label)) {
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

	for {
		i := indexOutside(rest, ',')
		if i < 0 {
			l.Operands = append(l.Operands, strings.TrimSpace(rest))
			return l, nil
		}
		l.Operands = append(l.Operands, strings.TrimSpace(rest[:i]))
		rest = rest[i+1:]
	}
}

// indexOutside returns the index of the first c in s that is not inside
// a "…" string, or -1 if there is none.
func indexOutside(s string, c byte) int {
	quoted := false
	for i := range len(s) {
		switch {
		case s[i] == '"':
			quoted = !quoted
		case s[i] == c && !quoted:
			return i
		}
	}
	return -1
}

// isWord reports whether s can be a label: non-empty, with no spaces
// and no quotes, so the colon in `data "x:y"` doesn't make one.
func isWord(s string) bool {
	return s != "" && !strings.ContainsAny(s, " \t\"")
}
