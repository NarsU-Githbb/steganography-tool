package steg

import (
"fmt"
	"image"
	"image/color"
	"image/png"
	"os"

)

func DecodeMessage(imagePath string) (string, error) {
	
	imageFile, err := os.Open(imagePath)
	if err != nil {
		return "", err
	}
	defer imageFile.Close()

	img, err := png.Decode(imageFile)
	if err != nil {
		return "", err
	}

	bounds := img.Bounds()
	var bits []byte
	var currentByte byte
	var bitCount int

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {

			/* This gets the color information for the current pixel.*/
			r, g, b, _ := img.At(x, y).RGBA()

			/* We want an 8-bit color value (0–255).*/ 

			channels := []byte{byte(r >> 8), byte(g >> 8), byte(b >> 8)}

			for _, ch := range channels {
				bit := ch & 1
				bits = append(bits, bit)
				
				// Build bytes on the fly to check for null terminator "\x00"

				currentByte = (currentByte << 1) | bit
				bitCount++
				
				if bitCount == 8 {
					if currentByte == 0x00 {
						return bitsToString(bits[:len(bits)-8]), nil
					}
					currentByte = 0
					bitCount = 0
				}
			}
		}
	}
}