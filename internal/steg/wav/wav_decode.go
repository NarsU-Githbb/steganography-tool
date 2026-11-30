package wav

import (
	"encoding/binary"
	"fmt"
	"invisibits/internal/steg"
)

func DecodeMessageWAV(fileBytes []byte) (string, error) {

	wavData, err := ReadWAVDataBytes(fileBytes)
	if err != nil {
		return "", err
	}

	if wavData.BitsPerSample != 16 {
		return "", fmt.Errorf("only 16-bit PCM WAV files are supported")
	}

	if wavData.Samples == nil || len(wavData.Samples.Data) == 0 {
		return "", fmt.Errorf("audio sample buffer is empty")
	}

	const headerSize = 10

	requiredHeaderBits := headerSize * 8

	var bits []byte
	bits = make([]byte, 0, requiredHeaderBits)
	var currentByte byte
	var bitCount int
	requiredBytes := 0
	for _, sample := range wavData.Samples.Data {
		bit := byte(sample & 1)

		bits = append(bits, bit)

		currentByte = (currentByte << 1) | bit
		bitCount++

		if bitCount == 8 {

			currentByte = 0
			bitCount = 0

			/* Once the complete header has been extracted,
			determine the total payload length. */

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

			// Stop after extracting the complete payload.

			if requiredBytes > 0 &&
				len(bits) == requiredBytes*8 {

				return steg.BitsToString(bits), nil
			}
		}
	}

	return "", fmt.Errorf("incomplete payload or message exceeds WAV capacity")
}
