package cpu

import (
	"bytes"
	"errors"
	"testing"

	"github.com/jgrecu/go-r8/isa"
)

func TestRunStopsAtHalt(t *testing.T) {
	t.Parallel()
	var c CPU
	copy(c.Memory[:], []byte{0x01, 0x01, 0x00}) // nop, nop, halt
	if err := c.Run(); err != nil {
		t.Fatal(err)
	}
	if !c.Halted {
		t.Error("Halted = false, want true")
	}
	if c.PC != 3 {
		t.Errorf("PC = %d, want 3", c.PC)
	}
}

func TestRunReturnsStepError(t *testing.T) {
	t.Parallel()
	var c CPU
	copy(c.Memory[:], []byte{0x01, 0xFE}) // nop, then an unknown opcode
	if err := c.Run(); err == nil {
		t.Fatal("Run = nil, want an error")
	}
}

func TestRunNHaltOnLastStep(t *testing.T) {
	t.Parallel()
	var c CPU
	copy(c.Memory[:], []byte{0x01, 0x00}) // nop, halt: exactly 2 steps
	if err := c.RunN(2); err != nil {
		t.Fatalf("RunN(2) = %v, want nil", err)
	}
}

func TestRunNReturnsStepError(t *testing.T) {
	t.Parallel()
	var c CPU
	copy(c.Memory[:], []byte{0x01, 0xFE})
	err := c.RunN(10)
	if err == nil {
		t.Fatal("RunN = nil, want an error")
	}
	if errors.Is(err, ErrStepLimit) {
		t.Fatal("got ErrStepLimit, want the unknown-opcode error")
	}
}

func TestRunNStepLimit(t *testing.T) {
	t.Parallel()
	var c CPU
	for i := range c.Memory {
		c.Memory[i] = 0x01 // nop everywhere: never halts
	}
	err := c.RunN(1000)
	if !errors.Is(err, ErrStepLimit) {
		t.Fatalf("RunN = %v, want ErrStepLimit", err)
	}
	if c.PC != 1000 {
		t.Errorf("PC = %d, want 1000", c.PC)
	}
}

func TestStepNop(t *testing.T) {
	t.Parallel()
	var c CPU
	c.Memory[0] = 0x01
	if err := c.Step(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 1 {
		t.Errorf("PC = %d, want 1", c.PC)
	}
	if c.Halted {
		t.Error("Halted = true, want false")
	}
}

func TestStepHalt(t *testing.T) {
	t.Parallel()
	var c CPU
	c.Memory[0] = 0x00
	if err := c.Step(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 1 {
		t.Errorf("PC = %d, want 1", c.PC)
	}
	if !c.Halted {
		t.Error("Halted = false, want true")
	}
}

func TestStepWhileHalted(t *testing.T) {
	t.Parallel()
	var c CPU
	c.Memory[0] = 0x00
	c.Memory[1] = 0x01
	if err := c.Step(); err != nil {
		t.Fatal(err)
	}
	if err := c.Step(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 1 {
		t.Errorf("PC = %d, want 1", c.PC)
	}
	if !c.Halted {
		t.Error("Halted = false, want true")
	}
}

func TestStepLdRN(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		mem   []byte
		reg   int  // register ID that should change
		want  byte // value it should hold
		wantZ bool
		wantN bool
	}{
		{"ld c, 0x7F", []byte{0x12, 0x7F}, 2, 0x7F, false, false},
		{"ld a, 0x07", []byte{0x10, 0x07}, 0, 0x07, false, false},
		{"ld h, 0x15", []byte{0x17, 0x15}, 7, 0x15, false, false},
		{"ld d, 0xFF", []byte{0x13, 0xFF}, 3, 0xFF, false, true},
		{"ld d, 0x00", []byte{0x13, 0x00}, 3, 0x00, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			copy(c.Memory[:], tt.mem)
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.PC != 2 {
				t.Errorf("PC = %d, want 2", c.PC)
			}
			if c.R[tt.reg] != tt.want {
				t.Errorf("R[%d] = 0x%02X, want 0x%02X", tt.reg, c.R[tt.reg], tt.want)
			}
			if got := c.PS&FlagZ != 0; got != tt.wantZ {
				t.Errorf("Z = %v, want %v", got, tt.wantZ)
			}
			if got := c.PS&FlagN != 0; got != tt.wantN {
				t.Errorf("N = %v, want %v", got, tt.wantN)
			}
		})
	}
}

func TestStepLdRNClearsOldFlags(t *testing.T) {
	t.Parallel()
	var c CPU
	c.PS = FlagZ | FlagN                  // as if an earlier instruction left both on
	copy(c.Memory[:], []byte{0x10, 0x05}) // ld a, 0x05
	if err := c.Step(); err != nil {
		t.Fatal(err)
	}
	if c.PS&FlagZ != 0 {
		t.Error("Z still on after loading 0x05, want off")
	}
	if c.PS&FlagN != 0 {
		t.Error("N still on after loading 0x05, want off")
	}
}

func TestStepIncR(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		op     byte
		reg    int  // register ID
		before byte // value in the register before Step
		want   byte // value after
		wantZ  bool
		wantN  bool
	}{
		{"inc d wraps", 0x33, 3, 0xFF, 0x00, true, false},
		{"inc a", 0x30, 0, 0x00, 0x01, false, false},
		{"inc h", 0x37, 7, 0x41, 0x42, false, false},
		{"inc b to 0x80", 0x31, 1, 0x7F, 0x80, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = tt.op
			c.R[tt.reg] = tt.before
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.PC != 1 {
				t.Errorf("PC = %d, want 1", c.PC)
			}
			if c.R[tt.reg] != tt.want {
				t.Errorf("R[%d] = 0x%02X, want 0x%02X", tt.reg, c.R[tt.reg], tt.want)
			}
			if got := c.PS&FlagZ != 0; got != tt.wantZ {
				t.Errorf("Z = %v, want %v", got, tt.wantZ)
			}
			if got := c.PS&FlagN != 0; got != tt.wantN {
				t.Errorf("N = %v, want %v", got, tt.wantN)
			}
		})
	}
}

func TestStepDecR(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		op     byte
		reg    int  // register ID
		before byte // value in the register before Step
		want   byte // value after
		wantZ  bool
		wantN  bool
	}{
		{"dec d wraps", 0x43, 3, 0x00, 0xFF, false, true},
		{"dec a", 0x40, 0, 0x01, 0x00, true, false},
		{"dec h", 0x47, 7, 0x41, 0x40, false, false},
		{"dec b to 0x80", 0x41, 1, 0x81, 0x80, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = tt.op
			c.R[tt.reg] = tt.before
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.PC != 1 {
				t.Errorf("PC = %d, want 1", c.PC)
			}
			if c.R[tt.reg] != tt.want {
				t.Errorf("R[%d] = 0x%02X, want 0x%02X", tt.reg, c.R[tt.reg], tt.want)
			}
			if got := c.PS&FlagZ != 0; got != tt.wantZ {
				t.Errorf("Z = %v, want %v", got, tt.wantZ)
			}
			if got := c.PS&FlagN != 0; got != tt.wantN {
				t.Errorf("N = %v, want %v", got, tt.wantN)
			}
		})
	}
}

func TestStepIncRR(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		op       byte
		hi       int  // index of the high register in R
		beforeHi byte // value in R[hi] before Step
		beforeLo byte // value in R[hi+1] before Step
		wantHi   byte
		wantLo   byte
	}{
		{"inc ab carries", 0x38, 0, 0x00, 0xFF, 0x01, 0x00},
		{"inc gh", 0x3B, 6, 0x12, 0x34, 0x12, 0x35},
		{"inc cd wraps", 0x39, 2, 0xFF, 0xFF, 0x00, 0x00},
		{"inc ef low only", 0x3A, 4, 0xBE, 0xEF, 0xBE, 0xF0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = tt.op
			c.R[tt.hi] = tt.beforeHi
			c.R[tt.hi+1] = tt.beforeLo
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.PC != 1 {
				t.Errorf("PC = %d, want 1", c.PC)
			}
			if c.R[tt.hi] != tt.wantHi || c.R[tt.hi+1] != tt.wantLo {
				t.Errorf("pair = %02X %02X, want %02X %02X",
					c.R[tt.hi], c.R[tt.hi+1], tt.wantHi, tt.wantLo)
			}
		})
	}
}

func TestStepDecRR(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		op       byte
		hi       int  // index of the high register in R
		beforeHi byte // value in R[hi] before Step
		beforeLo byte // value in R[hi+1] before Step
		wantHi   byte
		wantLo   byte
	}{
		{"dec ab borrows", 0x48, 0, 0x01, 0x00, 0x00, 0xFF},
		{"dec gh", 0x4B, 6, 0x12, 0x35, 0x12, 0x34},
		{"dec cd wraps", 0x49, 2, 0x00, 0x00, 0xFF, 0xFF},
		{"dec ef", 0x4A, 4, 0x30, 0x00, 0x2F, 0xFF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = tt.op
			c.R[tt.hi] = tt.beforeHi
			c.R[tt.hi+1] = tt.beforeLo
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.PC != 1 {
				t.Errorf("PC = %d, want 1", c.PC)
			}
			if c.R[tt.hi] != tt.wantHi || c.R[tt.hi+1] != tt.wantLo {
				t.Errorf("pair = %02X %02X, want %02X %02X",
					c.R[tt.hi], c.R[tt.hi+1], tt.wantHi, tt.wantLo)
			}
		})
	}
}

func TestStepLdRRNN(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		mem    []byte
		hi     int // index of the high register in R
		wantHi byte
		wantLo byte
	}{
		{"ld ab, 0xCAFE", []byte{0x18, 0xFE, 0xCA}, 0, 0xCA, 0xFE},
		{"ld ef, 0xBEEF", []byte{0x1A, 0xEF, 0xBE}, 4, 0xBE, 0xEF},
		{"ld gh, 0x1234", []byte{0x1B, 0x34, 0x12}, 6, 0x12, 0x34},
		{"ld cd, 0x00FF", []byte{0x19, 0xFF, 0x00}, 2, 0x00, 0xFF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			copy(c.Memory[:], tt.mem)
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.PC != 3 {
				t.Errorf("PC = %d, want 3", c.PC)
			}
			if c.R[tt.hi] != tt.wantHi || c.R[tt.hi+1] != tt.wantLo {
				t.Errorf("pair = %02X %02X, want %02X %02X",
					c.R[tt.hi], c.R[tt.hi+1], tt.wantHi, tt.wantLo)
			}
		})
	}
}

func TestStepLdRRNNWrapsAtEndOfMemory(t *testing.T) {
	t.Parallel()
	var c CPU
	c.PC = 0xFFFE
	c.Memory[0xFFFE] = 0x18 // ld ab, NN
	c.Memory[0xFFFF] = 0xFE // low byte
	c.Memory[0x0000] = 0xCA // high byte, after wrapping
	if err := c.Step(); err != nil {
		t.Fatal(err)
	}
	if c.R[0] != 0xCA || c.R[1] != 0xFE {
		t.Errorf("ab = %02X %02X, want CA FE", c.R[0], c.R[1])
	}
	if c.PC != 0x0001 {
		t.Errorf("PC = 0x%04X, want 0x0001", c.PC)
	}
}

func TestStepSP(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		mem    []byte
		before uint16 // SP before Step
		want   uint16 // SP after wrapping
		wantPC uint16
	}{
		{"ld sp, 0xC000", []byte{0x1C, 0x00, 0xC0}, 0x0000, 0xC000, 3},
		{"inc sp", []byte{0x3C}, 0x00FF, 0x0100, 1},
		{"inc sp wraps", []byte{0x3C}, 0xFFFF, 0x0000, 1},
		{"dec sp", []byte{0x4C}, 0x3000, 0x2FFF, 1},
		{"dec sp wraps", []byte{0x4C}, 0x0000, 0xFFFF, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			copy(c.Memory[:], tt.mem)
			c.SP = tt.before
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.SP != tt.want {
				t.Errorf("SP = 0x%04X, want 0x%04X", c.SP, tt.want)
			}
			if c.PC != tt.wantPC {
				t.Errorf("PC = %d, want %d", c.PC, tt.wantPC)
			}
			if c.R != [8]byte{} {
				t.Errorf("R = % X, want all zero", c.R)
			}
		})
	}
}

func TestWord(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		addr uint16
		lo   byte // byte stored at addr
		hi   byte // byte stored at addr+1 (wrapping)
		want uint16
	}{
		{"start of memory", 0x0000, 0x34, 0x12, 0x1234},
		{"reset vector", 0xFFFE, 0xFE, 0xCA, 0xCAFE},
		{"wraps", 0xFFFF, 0xEF, 0xBE, 0xBEEF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[tt.addr] = tt.lo
			c.Memory[tt.addr+1] = tt.hi
			if got := c.word(tt.addr); got != tt.want {
				t.Errorf("word(0x%04X) = 0x%04X, want 0x%04X", tt.addr, got, tt.want)
			}
		})
	}
}

func TestSetZN16(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		v     uint16
		wantZ bool
		wantN bool
	}{
		{"zero", 0x0000, true, false},
		{"positive", 0x1234, false, false},
		{"bit 15 only", 0x8000, false, true},
		{"all ones", 0xFFFF, false, true},
		{"low byte zero, not zero", 0x0100, false, false},
		{"bit 7 set, still positive", 0x0080, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.PS = FlagZ | FlagN | FlagC // old flags, to check they're cleared and C survives
			c.setZN16(tt.v)
			if got := c.PS&FlagZ != 0; got != tt.wantZ {
				t.Errorf("Z = %v, want %v", got, tt.wantZ)
			}
			if got := c.PS&FlagN != 0; got != tt.wantN {
				t.Errorf("N = %v, want %v", got, tt.wantN)
			}
			if c.PS&FlagC == 0 {
				t.Error("C was cleared, want it left alone")
			}
		})
	}
}

func TestFlag(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		ps   byte
		f    byte
		want bool
	}{
		{"C is in {N, C}", FlagN | FlagC, FlagC, true},
		{"Z is not in {N, C}", FlagN | FlagC, FlagZ, false},
		{"Z is not in { }", 0, FlagZ, false},
	}
	for _, tt := range tests {
		var c CPU
		c.PS = tt.ps
		if got := c.flag(tt.f); got != tt.want {
			t.Errorf("%s: flag = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestSetFlag(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		ps   byte
		f    byte
		on   bool
		want byte
	}{
		{"add Z to {C}", FlagC, FlagZ, true, FlagZ | FlagC},
		{"add Z to {Z}: no change", FlagZ, FlagZ, true, FlagZ},
		{"remove N from {N, C}", FlagN | FlagC, FlagN, false, FlagC},
		{"remove Z from {C}: Z isn't there", FlagC, FlagZ, false, FlagC},
	}
	for _, tt := range tests {
		var c CPU
		c.PS = tt.ps
		c.setFlag(tt.f, tt.on)
		if c.PS != tt.want {
			t.Errorf("%s: PS = %08b, want %08b", tt.name, c.PS, tt.want)
		}
	}
}

func TestStep16BitFlags(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		mem   []byte
		r     [8]byte // registers before
		sp    uint16  // SP before
		wantZ bool
		wantN bool
	}{
		{"ld cd, 0x0000 (manual example)", []byte{0x19, 0x00, 0x00}, [8]byte{}, 0, true, false},
		{"ld ef, 0xFFFF", []byte{0x1A, 0xFF, 0xFF}, [8]byte{}, 0, false, true},
		{"inc ab to 0x0100", []byte{0x38}, [8]byte{0x00, 0xFF}, 0, false, false},
		{"inc ab to 0x8000", []byte{0x38}, [8]byte{0x7F, 0xFF}, 0, false, true},
		{"dec gh to 0x0000", []byte{0x4B}, [8]byte{6: 0x00, 7: 0x01}, 0, true, false},
		{"ld sp, 0x8000", []byte{0x1C, 0x00, 0x80}, [8]byte{}, 0, false, true},
		{"inc sp wraps to 0x0000", []byte{0x3C}, [8]byte{}, 0xFFFF, true, false},
		{"dec sp wraps to 0xFFFF", []byte{0x4C}, [8]byte{}, 0x0000, false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			copy(c.Memory[:], tt.mem)
			c.R = tt.r
			c.SP = tt.sp
			c.PS = FlagZ | FlagN | FlagC // old flags: must be replaced, C must survive
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.PS&FlagZ != 0; got != tt.wantZ {
				t.Errorf("Z = %v, want %v", got, tt.wantZ)
			}
			if got := c.PS&FlagN != 0; got != tt.wantN {
				t.Errorf("N = %v, want %v", got, tt.wantN)
			}
			if c.PS&FlagC == 0 {
				t.Error("C was cleared, want it left alone")
			}
		})
	}
}

func TestStepJmp(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		start  uint16 // PC before; the 3 jmp bytes go here
		lo, hi byte   // operand bytes
		wantPC uint16
	}{
		{"jmp 0xC000", 0x0000, 0x00, 0xC0, 0xC000},
		{"jmp 0x1234 from 0x0100", 0x0100, 0x34, 0x12, 0x1234},
		{"jmp to itself", 0x0200, 0x00, 0x02, 0x0200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.PC = tt.start
			c.Memory[tt.start] = 0xF7
			c.Memory[tt.start+1] = tt.lo
			c.Memory[tt.start+2] = tt.hi
			c.PS = FlagZ | FlagN | FlagC // must survive untouched
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.PC != tt.wantPC {
				t.Errorf("PC = 0x%04X, want 0x%04X", c.PC, tt.wantPC)
			}
			if c.PS != FlagZ|FlagN|FlagC {
				t.Errorf("PS = %08b, want flags unchanged", c.PS)
			}
		})
	}
}

func TestStepBra(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		start  uint16
		off    byte
		wantPC uint16
	}{
		{"forward +5", 0x0010, 0x05, 0x0017},
		{"zero: same as not branching", 0x0010, 0x00, 0x0012},
		{"-2: back to itself", 0x0100, 0xFE, 0x0100},
		{"-3: borrow", 0x0200, 0xFD, 0x01FF},
		{"+127: furthest forward", 0x0000, 0x7F, 0x0081},
		{"operand read after PC wraps", 0xFFFF, 0x01, 0x0002},
		{"target past end of memory", 0xFFF0, 0x20, 0x0012},
		{"target before start of memory", 0x0000, 0xFC, 0xFFFE},
		{"0x80: furthest back", 0x0100, 0x80, 0x0082},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.PC = tt.start
			c.Memory[tt.start] = 0xF0
			c.Memory[tt.start+1] = tt.off
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.PC != tt.wantPC {
				t.Errorf("PC = 0x%04X, want 0x%04X", c.PC, tt.wantPC)
			}
		})
	}
}

func TestStepBeqBne(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		op     byte
		ps     byte // flags before Step
		wantPC uint16
	}{
		{"beq, Z set: taken", 0xF1, FlagZ, 0x0047},
		{"beq, Z clear: not taken", 0xF1, 0, 0x0042},
		{"bne, Z clear: taken", 0xF2, 0, 0x0047},
		{"bne, Z set: not taken", 0xF2, FlagZ, 0x0042},
		{"beq, N and C set but Z clear: not taken", 0xF1, FlagN | FlagC, 0x0042},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.PC = 0x0040
			c.Memory[0x0040] = tt.op
			c.Memory[0x0041] = 0x05
			c.PS = tt.ps
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.PC != tt.wantPC {
				t.Errorf("PC = 0x%04X, want 0x%04X", c.PC, tt.wantPC)
			}
			if c.PS != tt.ps {
				t.Errorf("PS = %08b, want unchanged %08b", c.PS, tt.ps)
			}
		})
	}
}

func TestStepBcsBccBmiBpl(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		op     byte
		ps     byte // flags before Step
		wantPC uint16
	}{
		{"bcs, C set: taken", 0xF3, FlagC, 0x0047},
		{"bcs, C clear: not taken", 0xF3, FlagZ | FlagN, 0x0042},
		{"bcc, C clear: taken", 0xF4, FlagZ | FlagN, 0x0047},
		{"bcc, C set: not taken", 0xF4, FlagC, 0x0042},
		{"bmi, N set: taken", 0xF5, FlagN, 0x0047},
		{"bmi, N clear: not taken", 0xF5, FlagZ | FlagC, 0x0042},
		{"bpl, N clear: taken", 0xF6, FlagZ | FlagC, 0x0047},
		{"bpl, N set: not taken", 0xF6, FlagN, 0x0042},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.PC = 0x0040
			c.Memory[0x0040] = tt.op
			c.Memory[0x0041] = 0x05
			c.PS = tt.ps
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.PC != tt.wantPC {
				t.Errorf("PC = 0x%04X, want 0x%04X", c.PC, tt.wantPC)
			}
			if c.PS != tt.ps {
				t.Errorf("PS = %08b, want unchanged %08b", c.PS, tt.ps)
			}
		})
	}
}

// countdown: ld b, 3 / loop: dec b / bne loop / halt
var countdown = []byte{0x11, 0x03, 0x41, 0xF2, 0xFD, 0x00}

func TestRunCountdown(t *testing.T) {
	t.Parallel()
	var c CPU
	copy(c.Memory[:], countdown)
	if err := c.RunN(8); err != nil {
		t.Fatalf("RunN(8) = %v, want nil", err)
	}
	if c.R[1] != 0x00 {
		t.Errorf("b = 0x%02X, want 0x00", c.R[1])
	}
	if c.PS&FlagZ == 0 {
		t.Error("Z clear, want set")
	}
	if c.PC != 0x0006 {
		t.Errorf("PC = 0x%04X, want 0x0006", c.PC)
	}
}

func TestRunCountdownNeedsAllEightSteps(t *testing.T) {
	t.Parallel()
	var c CPU
	copy(c.Memory[:], countdown)
	if err := c.RunN(7); !errors.Is(err, ErrStepLimit) {
		t.Fatalf("RunN(7) = %v, want ErrStepLimit", err)
	}
}

func TestReset(t *testing.T) {
	t.Parallel()
	var c CPU
	c.Memory[0xFFFE] = 0x00 // vector, low byte
	c.Memory[0xFFFF] = 0xC0 // vector, high byte
	c.Memory[0x1234] = 0xAB // must survive the reset
	c.PC = 0x5555
	c.R[3] = 0x07
	c.PS = FlagZ | FlagN
	c.SP = 0x1000
	c.Halted = true

	c.Reset()

	if c.PC != 0xC000 {
		t.Errorf("PC = 0x%04X, want 0xC000", c.PC)
	}
	if c.R != [8]byte{} {
		t.Errorf("R = % X, want all zero", c.R)
	}
	if c.PS != 0 || c.SP != 0 || c.Halted {
		t.Errorf("PS = %08b, SP = 0x%04X, Halted = %v, want 0, 0, false", c.PS, c.SP, c.Halted)
	}
	if c.Memory[0x1234] != 0xAB {
		t.Errorf("Memory[0x1234] = 0x%02X, want 0xAB (reset must not touch memory)", c.Memory[0x1234])
	}
}

func TestLoadProgramSize(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		addr    uint16
		size    int
		wantErr bool
	}{
		{"fills memory up to the vector", 0x0000, 0xFFFE, false},
		{"one byte onto the vector", 0x0000, 0xFFFF, true},
		{"fills up to the vector from 0x0200", 0x0200, 0xFFFE - 0x0200, false},
		{"one byte too many from 0x0200", 0x0200, 0xFFFE - 0x0200 + 1, true},
		{"empty program at 0xFFFF", 0xFFFF, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			err := c.LoadProgram(make([]byte, tt.size), tt.addr)
			if got := errors.Is(err, ErrProgramTooLarge); got != tt.wantErr {
				t.Errorf("err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoadProgram(t *testing.T) {
	t.Parallel()
	var c CPU
	c.Halted = true
	if err := c.LoadProgram([]byte{0x11, 0x03, 0x00}, 0x0200); err != nil {
		t.Fatal(err)
	}
	if got := c.Memory[0x0200:0x0203]; !bytes.Equal(got, []byte{0x11, 0x03, 0x00}) {
		t.Errorf("program = % X, want 11 03 00", got)
	}
	if c.Memory[0xFFFE] != 0x00 || c.Memory[0xFFFF] != 0x02 {
		t.Errorf("vector = %02X %02X, want 0x00 0x02", c.Memory[0xFFFE], c.Memory[0xFFFF])
	}
	if c.PC != 0x0200 || c.Halted {
		t.Errorf("PC = 0x%04X, Halted = %v, want 0x0200, false", c.PC, c.Halted)
	}
}

func TestStepIllegalInstruction(t *testing.T) {
	t.Parallel()
	var c CPU
	c.PC = 0x0300
	c.Memory[0x0300] = 0xFE
	err := c.Step()
	e, ok := errors.AsType[*IllegalInstructionError](err)
	if !ok {
		t.Fatalf("err = %v, want *IllegalInstructionError", err)
	}
	if e.Opcode != 0xFE || e.PC != 0x0300 {
		t.Errorf("Opcode = 0x%02X, PC = 0x%04X, want 0xFE, 0x0300", e.Opcode, e.PC)
	}
	if c.PC != 0x0300 {
		t.Errorf("c.PC = 0x%04X, want unchanged 0x0300", c.PC)
	}
}

func TestStepLdR1R2(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		spec   byte
		src    byte // source register ID
		val    byte // value in the source before the step
		dst    byte // target register ID
		wantPS byte
	}{
		{"ld a, b: bit 7 sets N", 0x10, 1, 0x80, 0, FlagN | FlagC},
		{"ld h, a: zero sets Z", 0x07, 0, 0x00, 7, FlagZ | FlagC},
		{"ld c, f: positive clears Z and N", 0x52, 5, 0x2A, 2, FlagC},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x1E
			c.Memory[1] = tt.spec
			c.R[tt.dst] = 0x55 // old value: must be replaced
			c.R[tt.src] = tt.val
			c.PS = FlagZ | FlagN | FlagC // old flags: Z and N replaced, C must survive
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.R[tt.dst] != tt.val {
				t.Errorf("R[%d] = 0x%02X, want 0x%02X", tt.dst, c.R[tt.dst], tt.val)
			}
			if c.R[tt.src] != tt.val {
				t.Errorf("source R[%d] = 0x%02X, want 0x%02X unchanged", tt.src, c.R[tt.src], tt.val)
			}
			if c.PS != tt.wantPS {
				t.Errorf("PS = %08b, want %08b", c.PS, tt.wantPS)
			}
			if c.PC != 0x0002 {
				t.Errorf("PC = 0x%04X, want 0x0002", c.PC)
			}
		})
	}
}

func TestStepLdR1R2Pairs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		spec   byte
		src    isa.Reg // source pair ID
		dst    isa.Reg // target pair ID
		val    uint16  // value in the source before the step
		wantPS byte
	}{
		{"ld cd, ef: 0xFFFF sets N", 0xA9, 0xA, 0x9, 0xFFFF, FlagN | FlagC},
		{"ld ab, gh: zero sets Z", 0xB8, 0xB, 0x8, 0x0000, FlagZ | FlagC},
		{"ld gh, ab: positive clears Z and N", 0x8B, 0x8, 0xB, 0x1234, FlagC},
		{"ld ef, cd: 0x8000 sets N", 0x9A, 0x9, 0xA, 0x8000, FlagN | FlagC},
		{"ld cd, sp: sp as source (our choice)", 0xC9, 0xC, 0x9, 0x8000, FlagN | FlagC},
		{"ld sp, cd: sp as target (our choice)", 0x9C, 0x9, 0xC, 0x0000, FlagZ | FlagC},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x1E
			c.Memory[1] = tt.spec
			c.setReg16(tt.dst, 0x5555) // old value: must be replaced
			c.setReg16(tt.src, tt.val)
			c.PS = FlagZ | FlagN | FlagC // Z and N replaced, C must survive
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.reg16(tt.dst); got != tt.val {
				t.Errorf("target pair = 0x%04X, want 0x%04X", got, tt.val)
			}
			if got := c.reg16(tt.src); got != tt.val {
				t.Errorf("source pair = 0x%04X, want 0x%04X unchanged", got, tt.val)
			}
			if c.PS != tt.wantPS {
				t.Errorf("PS = %08b, want %08b", c.PS, tt.wantPS)
			}
			if c.PC != 0x0002 {
				t.Errorf("PC = 0x%04X, want 0x0002", c.PC)
			}
		})
	}
}

func TestStepLdR1R2Illegal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
	}{
		{"ld a, cd: pair into 8-bit (manual's example)", 0x90},
		{"ld cd, a: 8-bit into pair", 0x09},
		{"ld a, ab: 8 is the first pair, not an 8-bit register", 0x80},
		{"ld a, sp: 16-bit into 8-bit", 0xC0},
		{"source D is undefined", 0xD0},
		{"target F is undefined", 0x0F},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x1E
			c.Memory[1] = tt.spec
			c.R = [8]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
			c.PS = FlagN | FlagC
			before := c.R

			err := c.Step()
			e, ok := errors.AsType[*IllegalInstructionError](err)
			if !ok {
				t.Fatalf("want *IllegalInstructionError, got %v", err)
			}
			if e.Opcode != 0x1E || e.PC != 0x0000 {
				t.Errorf("error = {Opcode: 0x%02X, PC: 0x%04X}, want {0x1E, 0x0000}", e.Opcode, e.PC)
			}
			if c.PC != 0x0000 {
				t.Errorf("PC = 0x%04X, want 0x0000 (unchanged)", c.PC)
			}
			if c.R != before {
				t.Errorf("registers = % X, want % X (unchanged)", c.R, before)
			}
			if c.PS != FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b (unchanged)", c.PS, FlagN|FlagC)
			}
		})
	}
}

func TestStepLdRInd(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		spec   byte
		ptr    isa.Reg // pointer register ID (pair or sp)
		addr   uint16  // address held in the pointer
		val    byte    // byte in memory at addr
		dst    byte    // target register ID, a–h
		wantPS byte
	}{
		{"ld a, (cd)", 0x90, 0x9, 0xC000, 0x42, 0x0, FlagC},
		{"ld h, (ab): 0x80 sets N", 0x87, 0x8, 0x1234, 0x80, 0x7, FlagN | FlagC},
		{"ld c, (gh): last byte of memory", 0xB2, 0xB, 0xFFFF, 0x3C, 0x2, FlagC},
		{"ld d, (ef): zero sets Z", 0xA3, 0xA, 0x8000, 0x00, 0x3, FlagZ | FlagC},
		{"ld b, (sp): sp as pointer (our choice)", 0xC1, 0xC, 0x0200, 0x07, 0x1, FlagC},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x1D
			c.Memory[1] = tt.spec
			c.Memory[tt.addr] = tt.val
			c.setReg16(tt.ptr, tt.addr)
			c.R[tt.dst] = 0x55           // old value: must be replaced
			c.PS = FlagZ | FlagN | FlagC // Z and N replaced, C must survive
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.R[tt.dst]; got != tt.val {
				t.Errorf("target = 0x%02X, want 0x%02X", got, tt.val)
			}
			if got := c.reg16(tt.ptr); got != tt.addr {
				t.Errorf("pointer = 0x%04X, want 0x%04X unchanged", got, tt.addr)
			}
			if got := c.Memory[tt.addr]; got != tt.val {
				t.Errorf("Memory[0x%04X] = 0x%02X, want 0x%02X unchanged", tt.addr, got, tt.val)
			}
			if c.PS != tt.wantPS {
				t.Errorf("PS = %08b, want %08b", c.PS, tt.wantPS)
			}
			if c.PC != 0x0002 {
				t.Errorf("PC = 0x%04X, want 0x0002", c.PC)
			}
		})
	}
}

func TestStepLdRIndIllegal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
	}{
		{"ld ab, (cd): 16-bit target (manual's example)", 0x98},
		{"ld a, (c): 8-bit pointer", 0x20},
		{"ld sp, (cd): sp as target", 0x9C},
		{"pointer E is undefined", 0xE0},
		{"target F is undefined", 0x9F},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x1D
			c.Memory[1] = tt.spec
			c.R = [8]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
			c.PS = FlagN | FlagC
			before := c.R

			err := c.Step()
			e, ok := errors.AsType[*IllegalInstructionError](err)
			if !ok {
				t.Fatalf("want *IllegalInstructionError, got %v", err)
			}
			if e.Opcode != 0x1D || e.PC != 0x0000 {
				t.Errorf("error = {Opcode: 0x%02X, PC: 0x%04X}, want {0x1D, 0x0000}", e.Opcode, e.PC)
			}
			if c.PC != 0x0000 {
				t.Errorf("PC = 0x%04X, want 0x0000 (unchanged)", c.PC)
			}
			if c.R != before {
				t.Errorf("registers = % X, want % X (unchanged)", c.R, before)
			}
			if c.SP != 0 {
				t.Errorf("SP = 0x%04X, want 0x0000 (unchanged)", c.SP)
			}
			if c.PS != FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b (unchanged)", c.PS, FlagN|FlagC)
			}
		})
	}
}

func TestStepStRInd(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
		src  byte    // register being stored, a–h
		ptr  isa.Reg // pointer register ID (pair or sp)
		addr uint16  // address held in the pointer
		val  byte    // value in src
	}{
		{"ld (cd), a", 0x09, 0x0, 0x9, 0xC000, 0x42},
		{"ld (gh), b: last byte of memory", 0x1B, 0x1, 0xB, 0xFFFF, 0x80},
		{"ld (ef), h", 0x7A, 0x7, 0xA, 0x1234, 0x99},
		{"ld (sp), d: sp as pointer (our choice)", 0x3C, 0x3, 0xC, 0x0200, 0x00},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x28
			c.Memory[1] = tt.spec
			c.Memory[tt.addr] = 0x55 // old value: must be replaced
			c.R[tt.src] = tt.val
			c.setReg16(tt.ptr, tt.addr)
			c.PS = FlagZ | FlagN | FlagC // a store must leave all three alone
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.Memory[tt.addr]; got != tt.val {
				t.Errorf("Memory[0x%04X] = 0x%02X, want 0x%02X", tt.addr, got, tt.val)
			}
			if got := c.R[tt.src]; got != tt.val {
				t.Errorf("source = 0x%02X, want 0x%02X unchanged", got, tt.val)
			}
			if got := c.reg16(tt.ptr); got != tt.addr {
				t.Errorf("pointer = 0x%04X, want 0x%04X unchanged", got, tt.addr)
			}
			if c.PS != FlagZ|FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b unchanged", c.PS, FlagZ|FlagN|FlagC)
			}
			if c.PC != 0x0002 {
				t.Errorf("PC = 0x%04X, want 0x0002", c.PC)
			}
		})
	}
}

func TestStepStRIndIllegal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
	}{
		{"ld (cd), ab: 16-bit source (manual's example)", 0x89},
		{"ld (c), a: 8-bit pointer", 0x02},
		{"ld (cd), sp: sp as source", 0xC9},
		{"source D is undefined", 0xD9},
		{"pointer F is undefined", 0x0F},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x28
			c.Memory[1] = tt.spec
			c.R = [8]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
			c.PS = FlagN | FlagC
			before := c.R

			err := c.Step()
			e, ok := errors.AsType[*IllegalInstructionError](err)
			if !ok {
				t.Fatalf("want *IllegalInstructionError, got %v", err)
			}
			if e.Opcode != 0x28 || e.PC != 0x0000 {
				t.Errorf("error = {Opcode: 0x%02X, PC: 0x%04X}, want {0x28, 0x0000}", e.Opcode, e.PC)
			}
			if c.PC != 0x0000 {
				t.Errorf("PC = 0x%04X, want 0x0000 (unchanged)", c.PC)
			}
			if c.R != before {
				t.Errorf("registers = % X, want % X (unchanged)", c.R, before)
			}
			if c.PS != FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b (unchanged)", c.PS, FlagN|FlagC)
			}
			for i, b := range c.Memory[2:] {
				if b != 0 {
					t.Errorf("Memory[0x%04X] = 0x%02X, want 0x00: a trap must not store anything", i+2, b)
					break
				}
			}
		})
	}
}

func TestStepLdRIdx(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		spec   byte
		off    byte    // the third byte
		ptr    isa.Reg // pointer register ID (pair or sp)
		base   uint16  // value in the pointer
		addr   uint16  // base + off, worked out by hand
		val    byte    // byte in memory at addr
		dst    byte    // target register ID, a–h
		wantPS byte
	}{
		{"ld b, (cd+0x02): manual example, carry into high byte", 0x91, 0x02, 0x9, 0xBFFF, 0xC001, 0xAA, 0x1, FlagN | FlagC},
		{"ld a, (sp+0x01): sp as pointer, zero sets Z", 0xC0, 0x01, 0xC, 0xC000, 0xC001, 0x00, 0x0, FlagZ | FlagC},
		{"ld c, (gh+0x05): wraps to 0x0004 (our choice)", 0xB2, 0x05, 0xB, 0xFFFF, 0x0004, 0x3C, 0x2, FlagC},
		{"ld d, (ef+0xFF): 0xFF means +255, not -1 (our choice)", 0xA3, 0xFF, 0xA, 0x1000, 0x10FF, 0x7F, 0x3, FlagC},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x1F
			c.Memory[1] = tt.spec
			c.Memory[2] = tt.off
			c.Memory[tt.addr] = tt.val
			c.setReg16(tt.ptr, tt.base)
			c.R[tt.dst] = 0x55           // old value: must be replaced
			c.PS = FlagZ | FlagN | FlagC // Z and N replaced, C must survive
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.R[tt.dst]; got != tt.val {
				t.Errorf("target = 0x%02X, want 0x%02X (from address 0x%04X)", got, tt.val, tt.addr)
			}
			if got := c.reg16(tt.ptr); got != tt.base {
				t.Errorf("pointer = 0x%04X, want 0x%04X unchanged", got, tt.base)
			}
			if c.PS != tt.wantPS {
				t.Errorf("PS = %08b, want %08b", c.PS, tt.wantPS)
			}
			if c.PC != 0x0003 {
				t.Errorf("PC = 0x%04X, want 0x0003", c.PC)
			}
		})
	}
}

func TestStepLdRIdxIllegal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
	}{
		{"ld ab, (cd+0x01): 16-bit target", 0x98},
		{"ld a, (c+0x01): 8-bit pointer", 0x20},
		{"ld sp, (cd+0x01): sp as target", 0x9C},
		{"pointer E is undefined", 0xE0},
		{"target F is undefined", 0x9F},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x1F
			c.Memory[1] = tt.spec
			c.Memory[2] = 0x01 // offset: has nothing to do with the trap
			c.R = [8]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
			c.PS = FlagN | FlagC
			before := c.R

			err := c.Step()
			e, ok := errors.AsType[*IllegalInstructionError](err)
			if !ok {
				t.Fatalf("want *IllegalInstructionError, got %v", err)
			}
			if e.Opcode != 0x1F || e.PC != 0x0000 {
				t.Errorf("error = {Opcode: 0x%02X, PC: 0x%04X}, want {0x1F, 0x0000}", e.Opcode, e.PC)
			}
			if c.PC != 0x0000 {
				t.Errorf("PC = 0x%04X, want 0x0000 (unchanged)", c.PC)
			}
			if c.R != before {
				t.Errorf("registers = % X, want % X (unchanged)", c.R, before)
			}
			if c.SP != 0 {
				t.Errorf("SP = 0x%04X, want 0x0000 (unchanged)", c.SP)
			}
			if c.PS != FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b (unchanged)", c.PS, FlagN|FlagC)
			}
		})
	}
}

func TestStepStRIdx(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
		off  byte    // the third byte
		src  byte    // register being stored, a–h
		ptr  isa.Reg // pointer register ID (pair or sp)
		base uint16  // value in the pointer
		addr uint16  // base + off, worked out by hand
		val  byte    // value in src
	}{
		{"ld (cd+0x02), b: carry into high byte", 0x19, 0x02, 0x1, 0x9, 0xBFFF, 0xC001, 0xAA},
		{"ld (sp+0x04), a: manual example", 0x0C, 0x04, 0x0, 0xC, 0x0200, 0x0204, 0x42},
		{"ld (gh+0x05), c: wraps to 0x0004 (our choice)", 0x2B, 0x05, 0x2, 0xB, 0xFFFF, 0x0004, 0x3C},
		{"ld (ef+0xFF), d: 0xFF means +255, not -1 (our choice)", 0x3A, 0xFF, 0x3, 0xA, 0x1000, 0x10FF, 0x7F},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x2F
			c.Memory[1] = tt.spec
			c.Memory[2] = tt.off
			c.Memory[tt.addr] = 0x55 // old value: must be replaced
			c.R[tt.src] = tt.val
			c.setReg16(tt.ptr, tt.base)
			c.PS = FlagZ | FlagN | FlagC // a store must leave all three alone
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.Memory[tt.addr]; got != tt.val {
				t.Errorf("Memory[0x%04X] = 0x%02X, want 0x%02X", tt.addr, got, tt.val)
			}
			if got := c.R[tt.src]; got != tt.val {
				t.Errorf("source = 0x%02X, want 0x%02X unchanged", got, tt.val)
			}
			if got := c.reg16(tt.ptr); got != tt.base {
				t.Errorf("pointer = 0x%04X, want 0x%04X unchanged", got, tt.base)
			}
			if c.PS != FlagZ|FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b unchanged", c.PS, FlagZ|FlagN|FlagC)
			}
			if c.PC != 0x0003 {
				t.Errorf("PC = 0x%04X, want 0x0003", c.PC)
			}
		})
	}
}

func TestStepStRIdxIllegal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
	}{
		{"ld (cd+0x01), ab: 16-bit source", 0x89},
		{"ld (c+0x01), a: 8-bit pointer", 0x02},
		{"ld (cd+0x01), sp: sp as source", 0xC9},
		{"source D is undefined", 0xD9},
		{"pointer F is undefined", 0x0F},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x2F
			c.Memory[1] = tt.spec
			c.Memory[2] = 0x01 // offset: has nothing to do with the trap
			c.R = [8]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
			c.PS = FlagN | FlagC
			before := c.R

			err := c.Step()
			e, ok := errors.AsType[*IllegalInstructionError](err)
			if !ok {
				t.Fatalf("want *IllegalInstructionError, got %v", err)
			}
			if e.Opcode != 0x2F || e.PC != 0x0000 {
				t.Errorf("error = {Opcode: 0x%02X, PC: 0x%04X}, want {0x2F, 0x0000}", e.Opcode, e.PC)
			}
			if c.PC != 0x0000 {
				t.Errorf("PC = 0x%04X, want 0x0000 (unchanged)", c.PC)
			}
			if c.R != before {
				t.Errorf("registers = % X, want % X (unchanged)", c.R, before)
			}
			if c.PS != FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b (unchanged)", c.PS, FlagN|FlagC)
			}
			for i, b := range c.Memory[3:] {
				if b != 0 {
					t.Errorf("Memory[0x%04X] = 0x%02X, want 0x00: a trap must not store anything", i+3, b)
					break
				}
			}
		})
	}
}

func TestStepStAbs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		op     byte
		lo, hi byte   // address bytes, low first
		addr   uint16 // the same address, written out by hand
		src    byte   // register ID being stored
		val    byte
	}{
		{"ld 0x1234, a", 0x20, 0x34, 0x12, 0x1234, 0x0, 0x42},
		{"ld 0x00FF, b: high byte zero", 0x21, 0xFF, 0x00, 0x00FF, 0x1, 0x80},
		{"ld 0xC000, d", 0x23, 0x00, 0xC0, 0xC000, 0x3, 0x00},
		{"ld 0xFFFF, h: last byte of memory", 0x27, 0xFF, 0xFF, 0xFFFF, 0x7, 0x3C},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = tt.op
			c.Memory[1] = tt.lo
			c.Memory[2] = tt.hi
			c.Memory[tt.addr] = 0x55 // old value: must be replaced
			c.R[tt.src] = tt.val
			c.PS = FlagZ | FlagN | FlagC // a store must leave all three alone
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.Memory[tt.addr]; got != tt.val {
				t.Errorf("Memory[0x%04X] = 0x%02X, want 0x%02X", tt.addr, got, tt.val)
			}
			if got := c.R[tt.src]; got != tt.val {
				t.Errorf("source = 0x%02X, want 0x%02X unchanged", got, tt.val)
			}
			if c.PS != FlagZ|FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b unchanged", c.PS, FlagZ|FlagN|FlagC)
			}
			if c.PC != 0x0003 {
				t.Errorf("PC = 0x%04X, want 0x0003", c.PC)
			}
		})
	}
}

func TestStepStImmInd(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
		val  byte    // N, the third byte
		ptr  isa.Reg // pointer register ID (pair or sp)
		addr uint16  // address held in the pointer
	}{
		{"ld (cd), 0xFF: manual example", 0x09, 0xFF, 0x9, 0xD000},
		{"ld (gh), 0x07", 0x0B, 0x07, 0xB, 0x1234},
		{"ld (ab), 0x01: last byte of memory", 0x08, 0x01, 0x8, 0xFFFF},
		{"ld (sp), 0x80: sp as pointer (our choice)", 0x0C, 0x80, 0xC, 0x0200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x29
			c.Memory[1] = tt.spec
			c.Memory[2] = tt.val
			c.Memory[tt.addr] = 0x55 // old value: must be replaced
			c.setReg16(tt.ptr, tt.addr)
			c.PS = FlagZ | FlagN | FlagC // a store must leave all three alone
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.Memory[tt.addr]; got != tt.val {
				t.Errorf("Memory[0x%04X] = 0x%02X, want 0x%02X", tt.addr, got, tt.val)
			}
			if got := c.reg16(tt.ptr); got != tt.addr {
				t.Errorf("pointer = 0x%04X, want 0x%04X unchanged", got, tt.addr)
			}
			if c.PS != FlagZ|FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b unchanged", c.PS, FlagZ|FlagN|FlagC)
			}
			if c.PC != 0x0003 {
				t.Errorf("PC = 0x%04X, want 0x0003", c.PC)
			}
		})
	}
}

func TestStepStImmIndIllegal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
	}{
		{"ld (a), N: 8-bit pointer", 0x00},
		{"ld (h), N: 8-bit pointer", 0x07},
		{"left digit not 0", 0x19},
		{"pointer D is undefined", 0x0D},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x29
			c.Memory[1] = tt.spec
			c.Memory[2] = 0x05 // N: has nothing to do with the trap
			c.R = [8]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
			c.PS = FlagN | FlagC
			before := c.R

			err := c.Step()
			e, ok := errors.AsType[*IllegalInstructionError](err)
			if !ok {
				t.Fatalf("want *IllegalInstructionError, got %v", err)
			}
			if e.Opcode != 0x29 || e.PC != 0x0000 {
				t.Errorf("error = {Opcode: 0x%02X, PC: 0x%04X}, want {0x29, 0x0000}", e.Opcode, e.PC)
			}
			if c.PC != 0x0000 {
				t.Errorf("PC = 0x%04X, want 0x0000 (unchanged)", c.PC)
			}
			if c.R != before {
				t.Errorf("registers = % X, want % X (unchanged)", c.R, before)
			}
			if c.PS != FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b (unchanged)", c.PS, FlagN|FlagC)
			}
		})
	}
}

func TestStepIncInd(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		spec   byte
		ptr    isa.Reg // pointer register ID (pair or sp)
		addr   uint16  // address held in the pointer
		before byte    // box value before
		after  byte    // box value after
		wantPS byte
	}{
		{"inc (cd)", 0x09, 0x9, 0xC000, 0x41, 0x42, FlagC},
		{"inc (gh): manual example", 0x0B, 0xB, 0xDADA, 0x01, 0x02, FlagC},
		{"inc (ab): 0xFF wraps to 0x00, sets Z", 0x08, 0x8, 0xFFFF, 0xFF, 0x00, FlagZ | FlagC},
		{"inc (sp): 0x7F to 0x80 sets N (our choice: sp)", 0x0C, 0xC, 0x0200, 0x7F, 0x80, FlagN | FlagC},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x3D
			c.Memory[1] = tt.spec
			c.Memory[tt.addr] = tt.before
			c.setReg16(tt.ptr, tt.addr)
			c.PS = FlagZ | FlagN | FlagC // Z and N replaced, C must survive
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.Memory[tt.addr]; got != tt.after {
				t.Errorf("Memory[0x%04X] = 0x%02X, want 0x%02X", tt.addr, got, tt.after)
			}
			if got := c.reg16(tt.ptr); got != tt.addr {
				t.Errorf("pointer = 0x%04X, want 0x%04X unchanged", got, tt.addr)
			}
			if c.PS != tt.wantPS {
				t.Errorf("PS = %08b, want %08b", c.PS, tt.wantPS)
			}
			if c.PC != 0x0002 {
				t.Errorf("PC = 0x%04X, want 0x0002", c.PC)
			}
		})
	}
}

func TestStepIncIndIllegal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
	}{
		{"inc (a): 8-bit pointer", 0x00},
		{"inc (c): 8-bit pointer", 0x02},
		{"left digit not 0", 0x19},
		{"pointer D is undefined", 0x0D},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x3D
			c.Memory[1] = tt.spec
			c.R = [8]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
			c.PS = FlagN | FlagC
			before := c.R

			err := c.Step()
			e, ok := errors.AsType[*IllegalInstructionError](err)
			if !ok {
				t.Fatalf("want *IllegalInstructionError, got %v", err)
			}
			if e.Opcode != 0x3D || e.PC != 0x0000 {
				t.Errorf("error = {Opcode: 0x%02X, PC: 0x%04X}, want {0x3D, 0x0000}", e.Opcode, e.PC)
			}
			if c.PC != 0x0000 {
				t.Errorf("PC = 0x%04X, want 0x0000 (unchanged)", c.PC)
			}
			if c.R != before {
				t.Errorf("registers = % X, want % X (unchanged)", c.R, before)
			}
			if c.PS != FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b (unchanged)", c.PS, FlagN|FlagC)
			}
		})
	}
}

func TestStepDecInd(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		spec   byte
		ptr    isa.Reg // pointer register ID (pair or sp)
		addr   uint16  // address held in the pointer
		before byte    // box value before
		after  byte    // box value after
		wantPS byte
	}{
		{"dec (cd)", 0x09, 0x9, 0xC000, 0x42, 0x41, FlagC},
		{"dec (gh): 0x01 to 0x00 sets Z", 0x0B, 0xB, 0xDADA, 0x01, 0x00, FlagZ | FlagC},
		{"dec (ab): 0x00 wraps to 0xFF, sets N", 0x08, 0x8, 0xFFFF, 0x00, 0xFF, FlagN | FlagC},
		{"dec (sp): 0x80 to 0x7F clears N (our choice: sp)", 0x0C, 0xC, 0x0200, 0x80, 0x7F, FlagC},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x4D
			c.Memory[1] = tt.spec
			c.Memory[tt.addr] = tt.before
			c.setReg16(tt.ptr, tt.addr)
			c.PS = FlagZ | FlagN | FlagC // Z and N replaced, C must survive
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.Memory[tt.addr]; got != tt.after {
				t.Errorf("Memory[0x%04X] = 0x%02X, want 0x%02X", tt.addr, got, tt.after)
			}
			if got := c.reg16(tt.ptr); got != tt.addr {
				t.Errorf("pointer = 0x%04X, want 0x%04X unchanged", got, tt.addr)
			}
			if c.PS != tt.wantPS {
				t.Errorf("PS = %08b, want %08b", c.PS, tt.wantPS)
			}
			if c.PC != 0x0002 {
				t.Errorf("PC = 0x%04X, want 0x0002", c.PC)
			}
		})
	}
}

func TestStepDecIndIllegal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		spec byte
	}{
		{"dec (a): 8-bit pointer", 0x00},
		{"dec (c): 8-bit pointer", 0x02},
		{"left digit not 0", 0x19},
		{"pointer D is undefined", 0x0D},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0x4D
			c.Memory[1] = tt.spec
			c.R = [8]byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88}
			c.PS = FlagN | FlagC
			before := c.R

			err := c.Step()
			e, ok := errors.AsType[*IllegalInstructionError](err)
			if !ok {
				t.Fatalf("want *IllegalInstructionError, got %v", err)
			}
			if e.Opcode != 0x4D || e.PC != 0x0000 {
				t.Errorf("error = {Opcode: 0x%02X, PC: 0x%04X}, want {0x4D, 0x0000}", e.Opcode, e.PC)
			}
			if c.PC != 0x0000 {
				t.Errorf("PC = 0x%04X, want 0x0000 (unchanged)", c.PC)
			}
			if c.R != before {
				t.Errorf("registers = % X, want % X (unchanged)", c.R, before)
			}
			if c.PS != FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b (unchanged)", c.PS, FlagN|FlagC)
			}
		})
	}
}

func TestStepIncDecAbs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		op     byte
		lo, hi byte   // address bytes, low first
		addr   uint16 // the same address, written out by hand
		before byte
		after  byte
		wantPS byte
	}{
		{"inc (0xC000): manual example, 0xFF wraps, sets Z", 0x3E, 0x00, 0xC0, 0xC000, 0xFF, 0x00, FlagZ | FlagC},
		{"inc (0x1234)", 0x3E, 0x34, 0x12, 0x1234, 0x41, 0x42, FlagC},
		{"dec (0xFFFF): 0x00 wraps to 0xFF, sets N", 0x4E, 0xFF, 0xFF, 0xFFFF, 0x00, 0xFF, FlagN | FlagC},
		{"dec (0x00FF): 0x01 to 0x00 sets Z", 0x4E, 0xFF, 0x00, 0x00FF, 0x01, 0x00, FlagZ | FlagC},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = tt.op
			c.Memory[1] = tt.lo
			c.Memory[2] = tt.hi
			c.Memory[tt.addr] = tt.before
			c.PS = FlagZ | FlagN | FlagC // Z and N replaced, C must survive
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.Memory[tt.addr]; got != tt.after {
				t.Errorf("Memory[0x%04X] = 0x%02X, want 0x%02X", tt.addr, got, tt.after)
			}
			if c.PS != tt.wantPS {
				t.Errorf("PS = %08b, want %08b", c.PS, tt.wantPS)
			}
			if c.PC != 0x0003 {
				t.Errorf("PC = 0x%04X, want 0x0003", c.PC)
			}
		})
	}
}

func TestStepTrapPutchar(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		a    byte
	}{
		{"H", 0x48},
		{"i", 0x69},
		{"zero byte", 0x00},
		{"0xFF", 0xFF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			var out bytes.Buffer
			c.Out = &out
			c.Memory[0] = 0xF9
			c.Memory[1] = 0x20
			c.R[0] = tt.a
			c.PS = FlagZ | FlagN | FlagC // trap must leave all three alone
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := out.Bytes(); !bytes.Equal(got, []byte{tt.a}) {
				t.Errorf("out = % X, want %02X", got, tt.a)
			}
			if c.R[0] != tt.a {
				t.Errorf("a = 0x%02X, want 0x%02X unchanged", c.R[0], tt.a)
			}
			if c.PS != FlagZ|FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b unchanged", c.PS, FlagZ|FlagN|FlagC)
			}
			if c.PC != 0x0002 {
				t.Errorf("PC = 0x%04X, want 0x0002", c.PC)
			}
		})
	}
}

func TestStepTrapPutcharNilOut(t *testing.T) {
	t.Parallel()
	var c CPU // Out is nil: output is discarded, nothing crashes
	c.Memory[0] = 0xF9
	c.Memory[1] = 0x20
	c.R[0] = 0x48
	if err := c.Step(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 0x0002 {
		t.Errorf("PC = 0x%04X, want 0x0002", c.PC)
	}
}

func TestStepTrapUnhandled(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		code byte
	}{
		{"0x00: CPU exception range", 0x00},
		{"0x1F: interrupt range", 0x1F},
		{"0x21: user range, not putchar", 0x21},
		{"0x3F: last valid code", 0x3F},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			var out bytes.Buffer
			c.Out = &out
			c.Memory[0] = 0xF9
			c.Memory[1] = tt.code
			c.R[0] = 0x48
			err := c.Step()
			e, ok := errors.AsType[*UnhandledTrapError](err)
			if !ok {
				t.Fatalf("want *UnhandledTrapError, got %v", err)
			}
			if e.Code != tt.code || e.PC != 0x0000 {
				t.Errorf("error = {Code: 0x%02X, PC: 0x%04X}, want {0x%02X, 0x0000}", e.Code, e.PC, tt.code)
			}
			if c.PC != 0x0000 {
				t.Errorf("PC = 0x%04X, want 0x0000 (unchanged)", c.PC)
			}
			if out.Len() != 0 {
				t.Errorf("out = % X, want nothing written", out.Bytes())
			}
		})
	}
}

func TestStepTrapIllegal(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		code byte
	}{
		{"0x40: one past the last code", 0x40},
		{"0xFF", 0xFF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.Memory[0] = 0xF9
			c.Memory[1] = tt.code
			err := c.Step()
			e, ok := errors.AsType[*IllegalInstructionError](err)
			if !ok {
				t.Fatalf("want *IllegalInstructionError, got %v", err)
			}
			if e.Opcode != 0xF9 || e.PC != 0x0000 {
				t.Errorf("error = {Opcode: 0x%02X, PC: 0x%04X}, want {0xF9, 0x0000}", e.Opcode, e.PC)
			}
			if c.PC != 0x0000 {
				t.Errorf("PC = 0x%04X, want 0x0000 (unchanged)", c.PC)
			}
		})
	}
}

func TestStepPushR(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		op     byte
		sp     uint16
		wantSP uint16
	}{
		{"push a", 0xD0, 0x0205, 0x0204},
		{"push b", 0xD1, 0x0204, 0x0203},
		{"push h", 0xD7, 0x0206, 0x205},
		{"push at 0x0000 wraps sp", 0xD0, 0x0000, 0xFFFF},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			for i := range c.R {
				c.R[i] = byte(0x10 + i) // a=0x10, b=0x11 … h=0x17
			}
			want := c.R[tt.op-0xD0]
			c.PC = 0x0100
			c.Memory[0x0100] = tt.op
			c.SP = tt.sp
			c.PS = FlagZ | FlagN | FlagC // push must leave all three alone
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.Memory[tt.sp] != want {
				t.Errorf("box 0x%04X = 0x%02X, want 0x%02X", tt.sp, c.Memory[tt.sp], want)
			}
			if c.SP != tt.wantSP {
				t.Errorf("SP = 0x%04X, want 0x%04X", c.SP, tt.wantSP)
			}
			if c.PC != 0x0101 {
				t.Errorf("PC = 0x%04X, want 0x0101", c.PC)
			}
			if c.PS != FlagZ|FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b unchanged", c.PS, FlagZ|FlagN|FlagC)
			}
		})
	}
}

func TestStepPopR(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		op     byte
		sp     uint16
		wantSP uint16
	}{
		{"pop a", 0xE0, 0x0204, 0x0205},
		{"pop c", 0xE2, 0x0203, 0x0204},
		{"pop h", 0xE7, 0x0205, 0x206},
		{"pop at 0xFFFF wraps sp", 0xE0, 0xFFFF, 0x0000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.PC = 0x0100
			c.Memory[0x0100] = tt.op
			c.Memory[tt.wantSP] = 0x99 // the value the last push left, one box above sp
			c.SP = tt.sp
			c.PS = FlagZ | FlagN | FlagC // pop r must leave all three alone
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if got := c.R[tt.op-0xE0]; got != 0x99 {
				t.Errorf("register = 0x%02X, want 0x99", got)
			}
			if c.SP != tt.wantSP {
				t.Errorf("SP = 0x%04X, want 0x%04X", c.SP, tt.wantSP)
			}
			if c.PC != 0x0101 {
				t.Errorf("PC = 0x%04X, want 0x0101", c.PC)
			}
			if c.PS != FlagZ|FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b unchanged", c.PS, FlagZ|FlagN|FlagC)
			}
		})
	}
}

func TestStepPushRR(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		op     byte
		sp     uint16
		wantSP uint16
	}{
		{"push ab", 0xD8, 0x0205, 0x0203},
		{"push gh", 0xDB, 0x0300, 0x02FE},
		{"push at 0x0000 wraps sp", 0xD8, 0x0000, 0xFFFE},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			for i := range c.R {
				c.R[i] = byte(0x10 + i) // a=0x10, b=0x11 … h=0x17
			}
			hi := (tt.op - 0xD8) * 2 // ab → a (0), cd → c (2), ef → e (4), gh → g (6)
			wantHigh, wantLow := c.R[hi], c.R[hi+1]
			c.PC = 0x0100
			c.Memory[0x0100] = tt.op
			c.SP = tt.sp
			c.PS = FlagZ | FlagN | FlagC // push must leave all three alone
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			if c.Memory[tt.sp] != wantHigh { // first write, at the starting sp
				t.Errorf("box 0x%04X = 0x%02X, want high byte 0x%02X", tt.sp, c.Memory[tt.sp], wantHigh)
			}
			if c.Memory[c.SP+1] != wantLow { // p. 43: SP+1 holds the low byte (our choice)
				t.Errorf("box SP+1 = 0x%02X, want low byte 0x%02X", c.Memory[c.SP+1], wantLow)
			}
			if c.SP != tt.wantSP {
				t.Errorf("SP = 0x%04X, want 0x%04X", c.SP, tt.wantSP)
			}
			if c.PC != 0x0101 {
				t.Errorf("PC = 0x%04X, want 0x0101", c.PC)
			}
			if c.PS != FlagZ|FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b unchanged", c.PS, FlagZ|FlagN|FlagC)
			}
		})
	}
}

func TestStepPopRR(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		op     byte
		sp     uint16
		wantSP uint16
	}{
		{"pop ab", 0xE8, 0x0203, 0x0205},
		{"pop gh", 0xEB, 0x02FE, 0x0300},
		{"pop at 0xFFFE wraps sp", 0xE8, 0xFFFE, 0x0000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CPU
			c.PC = 0x0100
			c.Memory[0x0100] = tt.op
			c.Memory[tt.sp+1] = 0x34 // low byte at SP+1 (p. 43, our choice)
			c.Memory[tt.sp+2] = 0x12 // high byte one box above
			c.SP = tt.sp
			c.PS = FlagZ | FlagN | FlagC // pop RR must leave all three alone
			if err := c.Step(); err != nil {
				t.Fatal(err)
			}
			hi := (tt.op - 0xE8) * 2 // ab → a, gh → g
			if c.R[hi] != 0x12 {
				t.Errorf("high register = 0x%02X, want 0x12", c.R[hi])
			}
			if c.R[hi+1] != 0x34 {
				t.Errorf("low register = 0x%02X, want 0x34", c.R[hi+1])
			}
			if c.SP != tt.wantSP {
				t.Errorf("SP = 0x%04X, want 0x%04X", c.SP, tt.wantSP)
			}
			if c.PC != 0x0101 {
				t.Errorf("PC = 0x%04X, want 0x0101", c.PC)
			}
			if c.PS != FlagZ|FlagN|FlagC {
				t.Errorf("PS = %08b, want %08b unchanged", c.PS, FlagZ|FlagN|FlagC)
			}
		})
	}
}

func TestStepCall(t *testing.T) {
	t.Parallel()
	var c CPU
	c.PC = 0x0100
	copy(c.Memory[0x0100:], []byte{0xF8, 0xF0, 0x01}) // call 0x01F0
	c.SP = 0x0205
	c.PS = FlagZ | FlagN | FlagC // call changes no flags (p. 43)
	if err := c.Step(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 0x01F0 {
		t.Errorf("PC = 0x%04X, want the target", c.PC)
	}
	if c.SP != 0x0203 {
		t.Errorf("SP = 0x%04X, want 0x0203: two bytes pushed", c.SP)
	}
	// p. 43: (SP+1) low byte, (SP+2) high byte of the return address.
	// word reads low byte first, so this is the frame table as one line.
	if got := c.word(c.SP + 1); got != 0x0103 {
		t.Errorf("return address at SP+1 = 0x%04X, want 0x0103", got)
	}
	if c.PS != FlagZ|FlagN|FlagC {
		t.Errorf("PS = %08b, want unchanged", c.PS)
	}
}

func TestStepCallReadsNNBeforePushing(t *testing.T) {
	t.Parallel()
	var c CPU
	c.PC = 0x0100
	copy(c.Memory[0x0100:], []byte{0xF8, 0x00, 0x20}) // call 0x2000: NN in boxes 0x0101, 0x0102
	c.SP = 0x0102                                     // the stack sits on top of NN
	if err := c.Step(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 0x2000 { // our choice: operands are read before any write
		t.Errorf("PC = 0x%04X, want 0x2000: NN must be read before the pushes overwrite it", c.PC)
	}
}

func TestStepRet(t *testing.T) {
	t.Parallel()
	var c CPU
	c.PC = 0x0400
	c.Memory[0x0400] = 0x07 // ret
	c.SP = 0x0203
	c.Memory[0x0204] = 0x03      // SP+1: return address low byte (p. 43)
	c.Memory[0x0205] = 0x01      // SP+2: high byte
	c.PS = FlagZ | FlagN | FlagC // ret changes no flags (p. 43)
	if err := c.Step(); err != nil {
		t.Fatal(err)
	}
	if c.PC != 0x0103 {
		t.Errorf("PC = 0x%04X, want the return address", c.PC)
	}
	if c.SP != 0x0205 {
		t.Errorf("SP = 0x%04X, want 0x0205: two bytes popped", c.SP)
	}
	if c.PS != FlagZ|FlagN|FlagC {
		t.Errorf("PS = %08b, want unchanged", c.PS)
	}
}

// call, then ret: back to the instruction after the call, sp where it started.
func TestStepCallRet(t *testing.T) {
	t.Parallel()
	var c CPU
	copy(c.Memory[0x0100:], []byte{0xF8, 0x00, 0x02}) // call 0x0200
	c.Memory[0x0200] = 0x07                           // ret
	c.PC = 0x0100
	c.SP = 0x0205
	for range 2 {
		if err := c.Step(); err != nil {
			t.Fatal(err)
		}
	}
	if c.PC != 0x0103 || c.SP != 0x0205 {
		t.Errorf("PC = 0x%04X, SP = 0x%04X, want 0x0103, 0x0205", c.PC, c.SP)
	}
}
