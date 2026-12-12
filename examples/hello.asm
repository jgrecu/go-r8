; hello.asm: print a zero-terminated string with trap 0x20, which writes a.
;
;   go run ./cmd/asm examples/hello.asm
;   go run ./cmd/monitor -go program.bin

        ld cd, msg      ; cd points at the next character
next:   ld a, (cd)      ; ld sets Z when it loads the terminating 0x00
        beq done
        trap 0x20       ; write a
        inc cd
        bra next
done:   halt

msg:    data "Hello, World", 0x0A, 0x00
