; this is comment
        ld a, 0x0A   ; load 10 into A
loop:
        dec a        ; decrement A
        bne loop     ; repeat until A is zero
        halt         ; stop
