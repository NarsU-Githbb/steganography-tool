package png 

import (
"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"invisibits/internal/steg"

)

/* EncodeMessagedPNG hides a message to png using the LSB Matching (±1) or optionally the 
LSB Substitution technique (if user uses secret flag in server startup).

Use Transform Domain LSB (DCT Coefficient embedding) for jpeg files
*/

func EncodeMessagePNG(inputPath string, message string) ([]byte, error) {

	// Add a null terminator marker "\x00" (00000000) so the decoder knows where to stop

	message += "\x00"
	bits := steg.stringToBits(message)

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

var buf bytes.Buffer
	err = png.Encode(&buf, outImg)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}	



  func EncodeMessagePNGSubs(inputPath string, message string) ([]byte, error) {
	message += "\x00"
	bits := steg.stringToBits(message)

	ogFile, err := os.Open(inputPath)
	if err != nil {
		return nil, err
	}
	defer ogFile.Close()

	img, err := png.Decode(ogFile)
	if err != nil {
		return nil, err
	}

	bounds := img.Bounds()
	
	var nrgbaImg *image.NRGBA
	if concrete, ok := img.(*image.NRGBA); ok {
		nrgbaImg = concrete
	} else {
		nrgbaImg = image.NewNRGBA(bounds)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				nrgbaImg.Set(x, y, img.At(x, y))
			}
		}
	}

	outImg := image.NewNRGBA(bounds)
	bitIndex := 0
	bitCount := len(bits)

	// LSB Substitution math on a single channel byte
	replaceByte := func(currentByte byte, secretBit byte) byte {
		return (currentByte & 254) | secretBit
	}

	// Loop applying Substitution Only
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := nrgbaImg.NRGBAAt(x, y)

			if bitIndex < bitCount { 
				c.R = replaceByte(c.R, bits[bitIndex])
				bitIndex++ 
			}
			if bitIndex < bitCount { 
				c.G = replaceByte(c.G, bits[bitIndex])
				bitIndex++ 
			}
			if bitIndex < bitCount { 
				c.B = replaceByte(c.B, bits[bitIndex])
				bitIndex++ 
			}

			outImg.SetNRGBA(x, y, c)
		}
	}

	if bitIndex < bitCount {
		return nil, fmt.Errorf("image is too small for substitution encoding")
	}

	// Encode to an in-memory buffer and return the bytes for your web handler
	var buf bytes.Buffer
	err = png.Encode(&buf, outImg)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

