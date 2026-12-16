# Emergency in space

![Gophers floating in space](img/space-gophers.webp)

Eleven hours and sixteen minutes ago, our scientists lost contact with the Trailblazer 1 probe en route to Proxima Centauri. Since then we've been trying without success to re-establish contact with the spacecraft's onboard computer. If we can't rectify the problem, we may be faced with a total loss of the vehicle and mission.

That's why we need your help.

## Classified briefing

Welcome to the Situation Room. Thank you for coming in at such short notice. Do you have coffee? Okay, then let's get right to it, because time is a factor.

For the last 15 years Trailblazer has been sailing serenely through interstellar space, sending back valuable science data and engineering telemetry, as the mission team tested, checked, and rechecked all the onboard instruments in preparation for the probe's flyby through the Prox Cen system and its many interesting exoplanets.

Then everything went dead.

The binary data modulated onto the optical carrier signal suddenly changed from valid telemetry data to a meaningless string of 1s. Since we're still receiving the signal, we know the spacecraft is intact, powered, and with its communication laser aimed correctly towards Earth. Doppler radar data indicates that its trajectory is unchanged, making it unlikely that the craft was hit by a meteorite or space debris. It's just no longer able to talk to us.

The problem appears to be localised to a subsystem known as the _RTFM_ (Remote Telemetry and Flight Management) computer, responsible for the communications link between the spacecraft and Earth. Engineers are speculating that its memory may have been corrupted by a cosmic ray impact, causing the software to malfunction.

That's where you come in. We urgently need your help to investigate the RTFM software issue. Specifically, we need a Go program that can execute code written for the spacecraft's onboard computer. A program like this is called an **emulator**: it acts like a model of the computer's central processing unit (**CPU**), and will enable us to write and test code before uploading it to the RTFM for real.

You might also have heard the term **virtual machine**, meaning not “nearly a machine”, but something more like “not physically a machine, but behaving in the same way”. Emulator, virtual machine, same thing.

It may sound complicated, but emulators are actually fairly easy to write, once you understand how the emulated machine (the **guest**) works. The RTFM computer uses a relatively small and simple CPU, compared to the one in your computer (the **host** machine).

This CPU is called the **R8**, and to emulate it, you'll be writing the necessary Go code to implement the R8's **instruction set**: the commands it understands.

The emulator lives in the `cpu/` package.

For the next challenge, read the tutorial:

* [Welcome to the machine: emulating a CPU](https://bitfieldconsulting.com/posts/welcome-to-machine)

## Usage

[![CI](https://github.com/jgrecu/go-r8/actions/workflows/ci.yml/badge.svg)](https://github.com/jgrecu/go-r8/actions/workflows/ci.yml)

The repository has two packages, asm (text ⇄ bytes) and cpu (runs bytes), plus two commands for working with R8 programs. The CPU and its assembly language are specified in the R8 Programmer's Manual; this emulator implements a subset of it so far.

### Instruction set

| Mnemonic | Opcode | Operand | Effect |
| -------- | ------ | ------- | ------ |
| `halt` | `0x00` | | stop execution |
| `nop` | `0x01` | | do nothing |
| `ret` | `0x07` | | pop the return address (low byte, then high) and jump to it |
| `ld R, N` | `0x10`–`0x17` | byte | load byte N into register R |
| `ld RR, NN` | `0x18`–`0x1B` | word or label | load word NN into pair RR |
| `ld sp, NN` | `0x1C` | word or label | load word NN into sp |
| `ld R, (RR)` | `0x1D` | | load byte at address in RR into R |
| `ld R1, R2` | `0x1E` | | copy register R2 into R1 (8-bit or 16-bit) |
| `ld R, (RR+N)` | `0x1F` | byte offset | load byte at address in RR + N into R |
| `ld NN, R` | `0x20`–`0x27` | address or label | store register R at 16-bit address NN |
| `ld (RR), R` | `0x28` | | store register R at address in RR |
| `ld (RR), N` | `0x29` | byte | store byte N at address in RR |
| `ld (RR+N), R` | `0x2F` | byte offset | store register R at address in RR + N |
| `inc R` | `0x30`–`0x37` | | increment register R |
| `inc RR` | `0x38`–`0x3B` | | increment pair RR |
| `inc sp` | `0x3C` | | increment sp |
| `inc (RR)` | `0x3D` | | increment byte at address in RR |
| `inc (NN)` | `0x3E` | address | increment byte at 16-bit address NN |
| `dec R` | `0x40`–`0x47` | | decrement register R |
| `dec RR` | `0x48`–`0x4B` | | decrement pair RR |
| `dec sp` | `0x4C` | | decrement sp |
| `dec (RR)` | `0x4D` | | decrement byte at address in RR |
| `dec (NN)` | `0x4E` | address | decrement byte at 16-bit address NN |
| `push R` | `0xD0`–`0xD7` | | store register R at address sp, then decrement sp |
| `push RR` | `0xD8`–`0xDB` | | push the high byte, then the low byte (as two `push R`) |
| `pop R` | `0xE0`–`0xE7` | | increment sp, then load byte at address sp into R |
| `pop RR` | `0xE8`–`0xEB` | | pop the low byte, then the high byte (reverse of `push RR`) |
| `bra` | `0xF0` | signed byte or label | branch always |
| `beq` | `0xF1` | signed byte or label | branch if Z is set |
| `bne` | `0xF2` | signed byte or label | branch if Z is clear |
| `bcs` | `0xF3` | signed byte or label | branch if C is set |
| `bcc` | `0xF4` | signed byte or label | branch if C is clear |
| `bmi` | `0xF5` | signed byte or label | branch if N is set |
| `bpl` | `0xF6` | signed byte or label | branch if N is clear |
| `jmp` | `0xF7` | address or label | jump to the 16-bit address |
| `call` | `0xF8` | address or label | push the address of the next instruction, then jump |
| `trap T` | `0xF9` | trap code `0x00`–`0x3F` | call trap T (see below) |

Branch offsets count from the start of the next instruction.

The stack grows downward, and sp points at the next free byte. Reset sets sp to `0x0000` and nothing checks its bounds, so set sp with `ld sp, NN` before using `push`, `pop` or `call`. Otherwise the first push overwrites address `0x0000` and sp wraps to `0xFFFF`, where the reset vector lives. The manual doesn't say which byte of a pair `push RR` stores first; we push the high byte first, so after the push sp+1 holds the low byte, as in the manual's call frame (p. 43). `call` pushes its return address the same way, high byte first, so `ret` finds the low byte at sp+1 and the high byte at sp+2; it reads NN before pushing, so a stack that overlaps the operand doesn't change the target. Neither changes the flags. `push ps` and `pop ps` (`0xDC`, `0xEC`) are not implemented yet, and `sp` can't be pushed. [`examples/pair.asm`](examples/pair.asm) copies `ab` into `cd` through the stack.

Trap `0x20` writes register `a` to the CPU's output as one byte, so a program can print. Any other code in range stops the CPU with an `*UnhandledTrapError`, since there's no trap table yet. A code above `0x3F` is an illegal instruction.

R is an 8-bit register (`a`–`h`). RR is a register pair (`ab`, `cd`, `ef`, `gh`), or in memory and register-copy instructions also `sp`. N is a byte (an unsigned `0`–`255` offset in `(RR+N)`), and NN is a 16-bit value or address (little-endian). Register-direct `ld`, `inc`, and `dec` forms put the register ID in the opcode's low nibble; memory-indirect and register-to-register forms encode register IDs in the following byte.

### Assembly syntax

```asm
        ld a, 0x0A   ; load 10 into A
loop:   dec a        ; decrement A
        bne loop     ; repeat until A is zero
        halt         ; stop
```

* Text after `;` is a comment, unless the `;` is inside a string.
* Whitespace only separates tokens, and commas separate operands with or without spaces. A comma inside a string is part of the string.
* As in the R8 manual, numbers must be `0x`-prefixed hex (`0x0A`). A raw branch offset is a two's complement byte, so `0xFD` means -3.
* `name:` defines a label at the address of the next instruction or data. Addresses start at 0. Label names are case-sensitive.
* A branch that names a label assembles to that label's offset. Any 16-bit operand can name one too, as in the manual: `jmp end`, `ld cd, table` and `ld counter, a` assemble the label's address. Other operands, such as 8-bit values, trap codes and `(NN)`, take numbers only.
* `data` puts bytes into the program, as in the manual: a comma-separated list of hex constants and `"…"` strings, such as `msg: data "Hello, World", 0x0A, 0x00`. A constant with 1-2 hex digits is a byte, and one with 3-4 is a little-endian word (`data 0xCAFE` gives `FE CA`, and `data 0x00FF` gives `FF 00`). A string gives its ASCII bytes, with no escapes, so write a newline as `0x0A` after the string.
* Lowercase register names (`a`–`h`, `ab`–`gh`, `sp`) always mean the register, so they can't be used as labels: `jmp a` is an error. `A` is a valid label.
* Each error message starts with the line number, for example `line 3: undefined label lop`. Label errors use the manual's wording: `undefined label NAME`, and for a branch whose target is outside -128 to +127 bytes from the next instruction, `displacement out of range: 0xEEFE` (the displacement as a 16-bit value).

### Commands

```sh
# Assemble source into machine code (writes program.bin by default; "-o -" writes to stdout).
go run ./cmd/asm [-o program.bin] program.asm

# Disassemble machine code back into source (prints to stdout by default; -o writes a file).
go run ./cmd/asm -d [-o program.src] program.bin

# Load a program at address 0 and step one instruction each time you press Enter.
# Each step prints the CPU state and the next instruction; trap 0x20 output appears in between.
go run ./cmd/monitor program.bin

# Run the program to halt, printing only what it writes through trap 0x20.
go run ./cmd/monitor -go program.bin
```

For example, the countdown loop above is in [`program.asm`](program.asm): assemble, disassemble and step through it with the commands as shown. In the output of `asm -d`, the label shows up as the raw offset: `bne 0xFD`. The generated `*.bin` and `*.src` files are gitignored.

[`examples/hello.asm`](examples/hello.asm) prints `Hello, World` by walking a zero-terminated string made with `data`:

```sh
go run ./cmd/asm examples/hello.asm
go run ./cmd/monitor -go program.bin
```

[`examples/call.asm`](examples/call.asm) prints two lines through one subroutine, with `call` and `ret`; run it the same way.

`asm -d` decodes every byte as an instruction, so it shows the string's bytes as instructions, or stops at one that isn't an instruction.

### Library

```go
program, err := asm.Assemble("ld a, 0x03\nloop: dec a\nbne loop\nhalt")
if err != nil {
	log.Fatal(err)
}
var c cpu.CPU
c.Out = os.Stdout // where trap 0x20 writes; nil discards
if err := c.LoadProgram(program, 0); err != nil {
	log.Fatal(err)
}
if err := c.RunN(1000); err != nil { // cpu.ErrStepLimit if it never halts
	log.Fatal(err)
}
fmt.Println(c.R[0]) // a = 0
```

`Step` runs one instruction, `Run` runs until `halt`, and `asm.Disassemble` converts machine code back into source. See the package docs (`go doc -all ./cpu`, `go doc -all ./asm`) for details.

### Development

```sh
gofmt -l .
go vet ./...
go test -race ./...
```

CI runs these same checks on every push to `main` and on every pull request.
