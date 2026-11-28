package asm

// Register IDs from the R8 manual.
var regID = map[string]byte{
	"a": 0x0, "b": 0x1, "c": 0x2, "d": 0x3,
	"e": 0x4, "f": 0x5, "g": 0x6, "h": 0x7,
	"ab": 0x8, "cd": 0x9, "ef": 0xA, "gh": 0xB,
	"sp": 0xC,
}

// specByte packs two register IDs: source in the left hex digit, target in the right.
func specByte(src, dst string) byte {
	return regID[src]<<4 | regID[dst]
}
