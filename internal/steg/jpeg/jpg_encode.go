package jpeg

import (
	"fmt"
	"invisibits/internal/steg"
	"math"
)

const (
	embedRow   = 3
	embedCol   = 4
	embedDelta = 24.0 // Higher delta increases survival after JPEG re-compression
)

// EmbedJPEGBits applies 2D DCT to each 8x8 Y-channel block, embeds a bit, and applies IDCT.

func EmbedJPEGBits(jpegData *JPEGData, bits []byte) error {
	bitIdx := 0
	bounds := jpegData.Img.Bounds()

	for by := 0; by < jpegData.BlocksY && bitIdx < len(bits); by++ {
		for bx := 0; bx < jpegData.BlocksX && bitIdx < len(bits); bx++ {
			var block [blockSize][blockSize]float64

			// Extract 8x8 luminance block and level-shift by -128
			for r := 0; r < blockSize; r++ {
				for c := 0; c < blockSize; c++ {
					px := bounds.Min.X + bx*blockSize + c
					py := bounds.Min.Y + by*blockSize + r
					off := jpegData.Img.YOffset(px, py)
					block[r][c] = float64(jpegData.Img.Y[off]) - 128.0
				}
			}

			// Forward 2D DCT + Quantized Bit Embedding

			coeffs := dct2D(block)
			coeffs[embedRow][embedCol] = embedBitQuantized(coeffs[embedRow][embedCol], embedDelta, int(bits[bitIdx]))
			bitIdx++

			// Inverse 2D DCT + Level-shift back and clamp to [0, 255]

			reconstructed := idct2D(coeffs)
			for r := 0; r < blockSize; r++ {
				for c := 0; c < blockSize; c++ {
					px := bounds.Min.X + bx*blockSize + c
					py := bounds.Min.Y + by*blockSize + r
					off := jpegData.Img.YOffset(px, py)
					val := math.Round(reconstructed[r][c] + 128.0)
					if val < 0 {
						val = 0
					} else if val > 255 {
						val = 255
					}
					jpegData.Img.Y[off] = uint8(val)
				}
			}
		}
	}

	return nil
}

/*
	embedBitQuantized() – Hides a message bit

embedBitQuantized adjusts coeff(u,v) using step delta so parity encodes bit (0 or 1).
*/
func embedBitQuantized(coeff, delta float64, bit int) float64 {
	q := math.Round(coeff / delta)
	if int(math.Abs(q))%2 != (bit & 1) {
		if coeff >= q*delta {
			q += 1
		} else {
			q -= 1
		}
	}
	return q * delta
}

// EncodeMessageJPEG embeds a text message into a JPEG and returns the encoded file bytes.

func EncodeMessageJPEG(inputPath []byte, message string) ([]byte, error) {
	jpegData, err := ReadJPEGData(inputPath)
	if err != nil {
		return nil, err
	}

	bits := steg.StringToBits(message)
	if len(bits) > jpegData.JPEGCapacity() {
		return nil, fmt.Errorf("message too large for JPEG image (need %d bits, have %d)", len(bits), jpegData.JPEGCapacity())
	}

	if err := EmbedJPEGBits(jpegData, bits); err != nil {
		return nil, err
	}

	return WriteJPEGData(jpegData)
}
