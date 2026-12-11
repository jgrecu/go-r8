package cpu_test

import (
	"testing"

	"github.com/jgrecu/go-r8/asm"
	"github.com/jgrecu/go-r8/cpu"
)

// TestRunsEverythingAsmSupports assembles one program per instruction kind,
// adds halt, and runs it. A red row means asm emits bytes the CPU won't run.
// Adding an instruction to asm? Add a line here too.
func TestRunsEverythingAsmSupports(t *testing.T) {
	t.Parallel()
	sources := []string{
		// registers
		"nop",
		"inc c",
		"dec e",
		"inc ab",
		"dec cd",
		"inc sp",
		"dec sp",
		"ld a, 0x10",
		"ld cd, 0xCAFE",
		"ld sp, 0x0200",
		"ld a, d",
		"ld ab, ef",
		// memory
		"ld c, (ab)",
		"ld b, (cd+0x03)",
		"ld cd, 0xC000\nld (cd), e",
		"ld ef, 0xC000\nld (ef+0x0A), d",
		"ld 0xC000, a",
		"ld cd, 0xC000\nld (cd), 0x07",
		"ld cd, 0xC000\ninc (cd)",
		"ld ef, 0xC000\ndec (ef)",
		"inc (0xC000)",
		"dec (0xC000)",
		// branches and jmp
		"bra end\nend:",
		"beq end\nend:",
		"bne end\nend:",
		"bcs end\nend:",
		"bcc end\nend:",
		"bmi end\nend:",
		"bpl end\nend:",
		"jmp end\nend:",
		// trap
		"ld a, 0x48\ntrap 0x20",
		// stack
		"ld sp, 0x0200\npush a\npop c",
	}
	for _, src := range sources {
		t.Run(src, func(t *testing.T) {
			prog, err := asm.Assemble(src + "\nhalt")
			if err != nil {
				t.Fatalf("assemble: %v", err)
			}
			var c cpu.CPU
			if err := c.LoadProgram(prog, 0x0000); err != nil {
				t.Fatalf("load: %v", err)
			}
			if err := c.RunN(100); err != nil { // nil only if it halted
				t.Fatalf("run % X: %v", prog, err)
			}
		})
	}
}
