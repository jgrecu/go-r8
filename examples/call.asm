; call.asm: print two strings through one subroutine, with call and ret.
;
;   go run ./cmd/asm examples/call.asm
;   go run ./cmd/monitor -go program.bin

        ld sp, 0xF000   ; call pushes the return address: give the stack room first
        ld cd, hi
        call print
        ld cd, bye
        call print
        halt

; print writes the zero-terminated string at cd with trap 0x20.
; It changes a and cd.
print:  ld a, (cd)      ; ld sets Z when it loads the terminating 0x00
        beq done
        trap 0x20       ; write a
        inc cd
        bra print
done:   ret             ; back to the instruction after the call

hi:     data "Hello", 0x0A, 0x00
bye:    data "Goodbye", 0x0A, 0x00
