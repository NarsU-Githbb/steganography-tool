package steg

import (
"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
)

func stringToBits(s string) []byte {
	var bits []byte
	for i := 0; i < len(s); i++ {
		b := s[i]

		/* Unpack each 8-bit character into individual 0 and 1 bytes.
		Iterating 7 down to 0 extracts bits from MSB (left) to LSB (right).
		
		(b>>j)&1) Shift the target bit to the rightmost position, then mask it with 1*/

		for j := 7; j >= 0; j-- {
			bits = append(bits, (b>>j)&1)
		}
	}
	return bits
}

func bitsToString(bits []byte) string {
	var bytes []byte

	/* adds 8 to index every loop, because it takes 8 bits to reconstruct
	 a single character. */

	for i := 0; i < len(bits); i += 8 {
		if i+8 > len(bits) {
			break
		}
		var b byte
		for j := 0; j < 8; j++ {
			b = (b << 1) | bits[i+j]
		}
		bytes = append(bytes, b)
	}
	return string(bytes)
}