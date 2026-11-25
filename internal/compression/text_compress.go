package compression

import (
    "bytes"
    "fmt"
)

type CompressionInfo struct {
    OriginalSize   int     `json:"originalSize"`
    CompressedSize int     `json:"compressedSize"`
    BytesSaved     int     `json:"bytesSaved"`
    SavingsPercent float64 `json:"savingsPercent"`
    Lossless       bool    `json:"lossless"`
}

func Compress(data []byte) []byte {
    return []byte(compressor.Replace(string(data)))
}

func Decompress(compressed []byte) []byte {
    return []byte(decompressor.Replace(string(compressed)))
}

func UseStaticDictionaryCompression(msg string) string {
    compressed := Compress([]byte(msg))
    return string(compressed)
}

func UseStaticDictionaryDecompression(msg string) string {
    restored := Decompress([]byte(msg))
    return string(restored)
}

//Use this function to show information inside browser

func CompressionStats(msg string) CompressionInfo {
    original := []byte(msg)
    compressed := Compress(original)
    restored := Decompress(compressed)

    saved := len(original) - len(compressed)

    var savings float64
    if len(original) > 0 {
        savings = float64(saved) / float64(len(original)) * 100
    }

    return CompressionStats{
        OriginalSize:   len(original),
        CompressedSize: len(compressed),
        BytesSaved:     saved,
        SavingsPercent: savings,
        Lossless:       bytes.Equal(original, restored),
    }
}