package steg

import (
	"bytes"
	"errors"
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

	var message bytes.Buffer
	var currentByte byte
	var bitCount int

	// Iterate through 8x8 luminance blocks
	for by := 0; by < jpegData.BlocksY; by++ {
		for bx := 0; bx < jpegData.BlocksX; bx++ {

			var block [blockSize][blockSize]float64

			// 3. Extract luminance values and level-shift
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

			// Reconstruct the original message bytes
			currentByte = (currentByte << 1) | byte(bit)
			bitCount++

			if bitCount == 8 {

				// Check for null terminator
				if currentByte == 0x00 {
					return message.String(), nil
				}

				message.WriteByte(currentByte)

				currentByte = 0
				bitCount = 0
			}
		}
	}

	return "", errors.New("message terminator not found")
}