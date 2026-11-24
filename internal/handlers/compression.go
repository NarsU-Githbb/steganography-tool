package handlers

import (
	"bytes"
	"unicode/utf8"
)

// Compress shrinks data using rune-aware Run-Length Encoding (safe for emojis as well).
// Format per streak: [1 byte: count (1..255)] + [1..4 bytes: UTF-8 rune]

func Compress(data []byte) []byte {
	if len(data) == 0 {
		return nil
	}

	var out bytes.Buffer
	i := 0

	for i < len(data) {
		// Decode the next full UTF-8 character (handles 1-byte ASCII up to 4-byte emojis)
		r, width := utf8.DecodeRune(data[i:])
		count := uint8(1)
		nextIdx := i + width

		// Keep counting while the exact same character repeats (max 255 per chunk)
		for nextIdx < len(data) && count < 255 {
			nextRune, nextWidth := utf8.DecodeRune(data[nextIdx:])
			if nextRune != r {
				break
			}
			count++
			nextIdx += nextWidth
		}

		// Write the 1-byte count, followed by the exact original bytes of that character
		out.WriteByte(count)
		out.Write(data[i : i+width])

		// Jump forward to the next different character
		i = nextIdx
	}

	return out.Bytes()
}

// Decompress restores the exact original bytes from RLE-compressed data.

func Decompress(compressed []byte) []byte {
	if len(compressed) == 0 {
		return nil
	}

	var out bytes.Buffer
	i := 0

	for i < len(compressed) {
		// Read the repeat count
		count := int(compressed[i])
		i++

		if i >= len(compressed) {
			break // Safety check against truncated/corrupted data
		}

		// Read the next UTF-8 character (1 to 4 bytes)
		_, width := utf8.DecodeRune(compressed[i:])
		charBytes := compressed[i : i+width]
		i += width

		// Write that character `count` times into the output buffer
		for c := 0; c < count; c++ {
			out.Write(charBytes)
		}
	}

	return out.Bytes()
}

// UseRLE compresses and verifies a message, returning a safe Base64 string for display/transport.
func UseRLE(msg string) string {

	//probably need to separate this function into encoding / decoding

	compressed := Compress([]byte(msg))
	restored := Decompress(compressed)

	fmt.Printf("Original size:   %d bytes\n", len(msg))
	fmt.Printf("Compressed size: %d bytes\n", len(compressed))
	fmt.Printf("Lossless match:  %v\n", bytes.Equal([]byte(msg), restored))

	// Base64 prevents raw count bytes (like 0x05 or 0xFF) from breaking string/JSON formatting
	
	return base64.StdEncoding.EncodeToString(compressed)
}