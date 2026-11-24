package wav 

import (

   "crypto/rand"
    "fmt"
    "math/big"
    "os"	
	"invisibits/internal/steg"

)

func EncodeMessageWAV(inputPath string, message string) ([]byte, error) {

    message += "\x00"
    bits := steg.stringToBits(message)

	// Read WAV structured data using your parser
	wavData, err := ReadWAVData(inputPath)
	if err != nil {
		return nil, err
	}

	if wavData.BitsPerSample != 16 {
		return nil, fmt.Errorf("only 16-bit PCM WAV files are supported in this example")
	}

	// Check available capacity
	if len(bits) > wavData.WavCapacity() {
		return nil, fmt.Errorf("WAV file is too small to hold the message")
	}

	if wavData.Samples == nil {
		return nil, fmt.Errorf("audio sample buffer is empty")
	}

    bitIndex := 0
    bitCount := len(bits)

       matchSample := func(sample int, secretBit byte) int16 {
		currentLSB := byte(sample & 1)
		if currentLSB != secretBit {
			n, _ := rand.Int(rand.Reader, big.NewInt(2))

			if n.Int64() == 0 {
				if sample < 32767 {
					sample++
				} else {
					sample--
				}
			} else {
				if sample > -32768 {
					sample--
				} else {
					sample++
				}
			}
		}
		return sample
	}

	// Iterate through the raw audio data 2 bytes at a time (16-bit samples)
	for i := 0; i < len(wavData.Samples.Data) && bitIndex < bitCount; i++ {
		sample := wavData.Samples.Data[i]

		// Apply LSB matching
		wavData.Samples.Data[i] = matchSample(sample, bits[bitIndex])
		bitIndex++
	}

	if bitIndex < bitCount {
		return nil, fmt.Errorf("audio file is too small to hold the message")
	}

	// Write back out using your WAV writer
	encoded, err := WriteWAVData(wavData)
	if err != nil {
		return nil, err
	}

	return encoded, nil
}

func EncodeMessageWAVSubs(inputPath string, message string) ([]byte, error) {

 message += "\x00"
    bits := steg.stringToBits(message)

	wavData, err := ReadWAVData(inputPath)
	if err != nil {
		return nil, err
	}

	if wavData.BitsPerSample != 16 {
		return nil, fmt.Errorf("only 16-bit PCM WAV files are supported in this example")
	}

	
	if len(bits) > wavData.WavCapacity() {
		return nil, fmt.Errorf("WAV file is too small to hold the message")
	}

	if wavData.Samples == nil {
		return nil, fmt.Errorf("audio sample buffer is empty")
	}


    bitIndex := 0
    bitCount := len(bits)

	// LSB Substitution math on a single channel byte
	replaceSample := func(sample int, secretBit byte) int {
        bitVal := int(secretBit - '0') 
        // Convert ASCII '0'/'1' to integer 0/1 if bits are stored as bytes
		return (sample &^ 1) | bitVal
	}

	for i := 0; i < len(wavData.Samples.Data) && bitIndex < bitCount; i++ {
		sample := wavData.Samples.Data[i]
		wavData.Samples.Data[i] = replaceSample(sample, bits[bitIndex])
		bitIndex++
	}

if bitIndex < bitCount {
		return nil, fmt.Errorf("audio file is too small to hold the message")
	}

    encoded, err := WriteWAVData(wavData)
    if err != nil {
        return nil, err
    }

    return encoded, nil

}