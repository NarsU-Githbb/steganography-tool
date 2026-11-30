package jpeg

import (
	"encoding/binary"
	"errors"
	"fmt"
	"invisibits/internal/steg"
	"math"
)

//extractBitQuantized() – Retrieves a hidden bit

func extractBitQuantized(coeff, delta float64) int {
	q := int(math.Abs(math.Round(coeff / delta)))
	return q % 2
}

// DecodeMessageJPEG extracts a hidden message from a JPEG image.

func DecodeMessageJPEG(fileBytes []byte) (string, error) {

	// Read JPEG data

	jpegData, err := ReadJPEGDataBytes(fileBytes)
	if err != nil {
		return "", err
	}

	bounds := jpegData.Img.Bounds()
	const headerSize = 10

	requiredHeaderBits := headerSize * 8

	var bits []byte
	bits = make([]byte, 0, requiredHeaderBits)

	var currentByte byte
	var bitCount int
	requiredBytes := 0

	// Iterate through 8x8 luminance blocks

	for by := 0; by < jpegData.BlocksY; by++ {
		for bx := 0; bx < jpegData.BlocksX; bx++ {

			var block [blockSize][blockSize]float64

			// Extract luminance values and level-shift

			for r := 0; r < blockSize; r++ {
				for c := 0; c < blockSize; c++ {

					px := bounds.Min.X + bx*blockSize + c
					py := bounds.Min.Y + by*blockSize + r

					off := jpegData.Img.YOffset(px, py)

					block[r][c] = float64(jpegData.Img.Y[off]) - 128.0
				}
			}

			// Apply forward DCT

			coeffs := dct2D(block)

			// Extract the embedded bit from the selected coefficient

			bit := extractBitQuantized(
				coeffs[embedRow][embedCol],
				embedDelta,
			)

			bits = append(bits, byte(bit))

			currentByte = (currentByte << 1) | byte(bit)
			bitCount++

			if bitCount == 8 {

				currentByte = 0
				bitCount = 0

				// Read the length after extracting the header.

				if len(bits) == requiredHeaderBits {

					header := steg.BitsToString(bits)

					if header[:4] != "INVB" {
						return "", fmt.Errorf("magic header not found")
					}

					messageLength := binary.BigEndian.Uint32(
						[]byte(header[6:10]),
					)

					requiredBytes = headerSize + int(messageLength)
				}

				if requiredBytes > 0 &&
					len(bits) == requiredBytes*8 {

					return steg.BitsToString(bits), nil
				}
			}
		}
	}

	return "", errors.New("incomplete payload or message exceeds JPEG capacity")
}
