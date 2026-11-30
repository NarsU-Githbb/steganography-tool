package histogram

import (
	"bytes"

	"github.com/go-audio/wav"
)

func BuildWavHistogram(fileBytes []byte) (HistogramResponse, error) {
	decoder := wav.NewDecoder(bytes.NewReader(fileBytes))
	buf, err := decoder.FullPCMBuffer()
	if err != nil {
		return HistogramResponse{}, err
	}

	bins := make([]int, 256)
	for _, sample := range buf.Data {

		// Low byte preserves the exact LSB even/odd pairs!

		bins[uint8(sample&0xFF)]++
	}

	return HistogramResponse{
		FileType: "wav",
		Labels:   []string{"PCM Low-Byte (0–255)"},
		Series:   [][]int{bins},
	}, nil
}
