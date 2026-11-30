package png

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image/color"
	"image/png"
)

func DecodeMessagePNG(fileBytes []byte) (string, error) {

	img, err := png.Decode(bytes.NewReader(fileBytes))
	if err != nil {
		return "", err
	}

	bounds := img.Bounds()
	var extractedBytes []byte
	var currentByte byte
	var bitCount int

	// Start by expecting at least the 10-byte magic header

	targetByteLength := 10
	headerParsed := false

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {

			/* This gets the color information for the current pixel.*/

			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)

			/* We want an 8-bit color value (0–255).*/

			channels := []byte{
				c.R,
				c.G,
				c.B,
			}

			for _, ch := range channels {
				bit := ch & 1

				currentByte = (currentByte << 1) | bit
				bitCount++

				if bitCount == 8 {
					extractedBytes = append(extractedBytes, currentByte)
					currentByte = 0
					bitCount = 0

					// Once we have the 10-byte header, read the exact message length

					if !headerParsed && len(extractedBytes) == 10 {
						if string(extractedBytes[:4]) != "INVB" {
							return "", errors.New("invalid magic header")
						}

						msgLen := binary.BigEndian.Uint32(extractedBytes[6:10])
						targetByteLength = 10 + int(msgLen)
						headerParsed = true
					}

					// Stop as soon as we have collected the header + full message

					if headerParsed && len(extractedBytes) == targetByteLength {
						fmt.Println("Extracted message:", extractedBytes)
						fmt.Println("Extracted HEX:", hex.EncodeToString(extractedBytes))
						return string(extractedBytes), nil
					}
				}
			}
		}
	}

	return "", errors.New("incomplete payload or no message found")
}
