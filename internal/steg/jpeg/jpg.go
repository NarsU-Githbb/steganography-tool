package jpeg

import (

    "bytes"
    "image"
    "image/draw"
    "image/jpeg"
    "os"
)


// JPEGData holds the decoded YCbCr planes and 8x8 block dimensions.

/* YCbCr =
• Y′ (Luma): Represents brightness or grayscale detail derived from gamma-corrected 
red, green, and blue values.
• Cb (Blue-difference chroma): Encodes how far the blue signal deviates from luma.
• Cr (Red-difference chroma): Encodes how far the red signal deviates from luma.
• Green reconstruction: Instead of a separate green channel, decoders calculate green from 
luma and the Cb and Cr values.
*/

type JPEGData struct {
	Img     *image.YCbCr
	BlocksX int
	BlocksY int
}

// Capacity returns the maximum number of bits (1 bit per 8x8 block), 
// minus the 32-bit length header.

func (j *JPEGData) JPEGCapacity() int {
	totalBlocks := j.BlocksX * j.BlocksY
	if totalBlocks <= 32 {
		return 0
	}
	return totalBlocks - 32
}

// ReadJPEGData opens a JPEG and ensures it is in mutable *image.YCbCr format.
func ReadJPEGData(inputPath string) (*JPEGData, error) {
	f, err := os.Open(inputPath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	src, err := jpeg.Decode(f)
	if err != nil {
		return nil, err
	}

	bounds := src.Bounds()
	ycbcr, ok := src.(*image.YCbCr)

	/*  Convert grayscale or other decoded models into YCbCr 4:4:4
		
	YCbCr 4:4:4 means no color compression (full resolution for every channel)
		
	draw.Draw copies the decoded pixels from src into that new ycbcr image buffer while
	automatically converting the color format.*/
		
	if !ok {
		ycbcr = image.NewYCbCr(bounds, image.YCbCrSubsampleRatio444)
		draw.Draw(ycbcr, bounds, src, bounds.Min, draw.Src)
	}

	return &JPEGData{
		Img:     ycbcr,
		BlocksX: bounds.Dx() / blockSize,
		BlocksY: bounds.Dy() / blockSize,
	}, nil
}

func ReadJPEGDataBytes(fileBytes []byte) (*JPEGData, error) {

      reader := bytes.NewReader(fileBytes)

    src, err := jpeg.Decode(reader)
    if err != nil {
        return nil, err
    }

    bounds := src.Bounds()
    ycbcr, ok := src.(*image.YCbCr)

    // Convert other decoded color models into YCbCr 4:4:4.
    if !ok {
        ycbcr = image.NewYCbCr(bounds, image.YCbCrSubsampleRatio444)
        draw.Draw(ycbcr, bounds, src, bounds.Min, draw.Src)
    }

    return &JPEGData{
        Img:     ycbcr,
        BlocksX: bounds.Dx() / blockSize,
        BlocksY: bounds.Dy() / blockSize,
    }, nil

}

// WriteJPEGData encodes the modified YCbCr image back into JPEG bytes.

func WriteJPEGData(jpegData *JPEGData) ([]byte, error) {
	var out bytes.Buffer
	// High quality (98-100) minimizes quantization loss so embedded parity survives
	err := jpeg.Encode(&out, jpegData.Img, &jpeg.Options{Quality: 98})
	if err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

