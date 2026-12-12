package isa

import "errors"

// Decode errors. Each one is wrapped with the details, so check for them
// with errors.Is.
var (
	ErrUnknownOpcode = errors.New("unknown opcode")  // "unknown opcode 0x02"
	ErrTruncated     = errors.New("truncated")       // "ld: truncated: need 3 bytes, have 2"
	ErrIllegal       = errors.New("illegal operand") // "ld: illegal operand 0x90" (mixed sizes, bad register, trap > 0x3F)
)

// Decode comes in Step 2, test-first.
