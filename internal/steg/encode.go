package steg 

import (
"fmt"
	"image"
	"image/color"
	"image/png"
	"os"

)

/* EncodeMessage hides a message to png using the LSB Matching (±1) or optionally the 
LSB Substitution technique (if user uses secret flag in server startup).

Use Transform Domain LSB (DCT Coefficient embedding) for jpeg files
*/

func EncodeMessage(inputPath, outputPath, message string, method string) error {

	// Add a null terminator marker "\x00" (00000000) so the decoder knows where to stop

	message += "\x00"
	bits := stringToBits(message)

	ogFile, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer ogFile.Close()

	img, err := png.Decode(ogFile)
	if err != nil {
		return err
	}

	bounds := img.Bounds()
	
	/* Ensure we are working with standard un-premultiplied 8-bit NRGBA to prevent 
	color drift */

	var nrgbaImg *image.NRGBA
	if concrete, ok := img.(*image.NRGBA); ok {
		nrgbaImg = concrete
	} else {

		// If it's a different format (like Paletted or RGB), convert it cleanly to NRGBA

		nrgbaImg = image.NewNRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				nrgbaImg.Set(x, y, img.At(x, y))
			}
		}
	}

	// Create our final destination image canvas

	outImg := image.NewNRGBA(bounds)

	bitIndex := 0
	bitCount := len(bits)

	// Optional LSB Substitution helper code:

	replaceByte := func(currentByte byte, secretBit byte) byte {
	// Clear the lowest bit using a bitmask (11111110) then bitwise OR the secret bit (0 or 1)
	return (currentByte & 254) | secretBit
	}

	// Default helper inner-function to perform the LSB Matching math on a single channel byte

	matchByte := func(currentByte byte, secretBit byte) byte {

		currentLSB := currentByte & 1
		if currentLSB != secretBit {
			// Randomly decide to add 1 or subtract 1 to mask statistical footprint
			n, _ := rand.Int(rand.Reader, big.NewInt(2))
			
			if n.Int64() == 0 {

				if currentByte < 255 {
					currentByte++

				} else {
					currentByte-- 
				}

			} else {

				if currentByte > 0 {
					currentByte--
				} else {
					currentByte++ 
				}
			}
		}
		return currentByte
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {

		for x := bounds.Min.X; x < bounds.Max.X; x++ {

			c := nrgbaImg.NRGBAAt(x, y)

			// Encode into Red channel using ±1 matching
			if bitIndex < bitCount {
				c.R = matchByte(c.R, bits[bitIndex])
				bitIndex++
			}
			// Encode into Green channel using ±1 matching
			if bitIndex < bitCount {
				c.G = matchByte(c.G, bits[bitIndex])
				bitIndex++
			}
			// Encode into Blue channel using ±1 matching
			if bitIndex < bitCount {
				c.B = matchByte(c.B, bits[bitIndex])
				bitIndex++
			}

			outImg.SetNRGBA(x, y, c)
		}
	}

	if bitIndex < bitCount {
		return fmt.Errorf("image is too small to hold the message")
	}

ext := filepath.Ext(inputPath)
filename := filepath.Base(inputPath)
name := filename[:len(filename)-len(ext)]

outputPath := filepath.Join(
    filepath.Dir(inputPath),
    name+"_steg"+ext,
)

newFile, err := os.Create(outputPath)
if err != nil {
    return err
}
defer newFile.Close()

return png.Encode(newFile, outImg)

	return png.Encode(NewFileFile, outImg)
}