package wav

import (
    "fmt"
    "strings"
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

   // Extract LSBs
    var bits []byte

    for _, sample := range wavData.Samples.Data {
        bits = append(bits, byte(sample&1))
    }

    message := steg.bitsToString(bits)

    // Find null terminator
    nullIndex := strings.IndexByte(message, '\x00')

    if nullIndex == -1 {
        return "", fmt.Errorf("message terminator not found")
    }

    return message[:nullIndex], nil

}