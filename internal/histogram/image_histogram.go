package histogram

import (
	"bytes"
	"image"
	"image/color"
)

type HistogramResponse struct {
	FileType string   `json:"file_type"`
	Labels   []string `json:"labels"` // e.g. ["Red", "Green", "Blue"] or ["PCM Low-Byte"]
	Series   [][]int  `json:"series"` // One 256-bin array per channel/series
}

func BuildImageHistogram(fileBytes []byte, fileType string) (HistogramResponse, error) {

	//"_" indicates as string & could be used for finding the filetype in some cases
	//it's not needed in this function tho

	img, _, err := image.Decode(bytes.NewReader(fileBytes))
	if err != nil {
		return HistogramResponse{}, err
	}

	rBins := make([]int, 256)
	gBins := make([]int, 256)
	bBins := make([]int, 256)

	bounds := img.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			rBins[c.R]++
			gBins[c.G]++
			bBins[c.B]++
		}
	}

	return HistogramResponse{
		FileType: fileType,
		Labels:   []string{"Red", "Green", "Blue"},
		Series:   [][]int{rBins, gBins, bBins},
	}, nil
}
