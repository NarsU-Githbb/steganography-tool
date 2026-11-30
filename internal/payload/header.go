package payload

import (
	"encoding/binary"
)

func AddMagicHeader(message string, encrypted bool) (string, error) {

	magic := []byte("INVB")
	version := byte(1)

	var encryptionFlag byte

	if encrypted {
		encryptionFlag = 1
	}

	// Convert message to bytes

	messageBytes := []byte(message)

	// Create 10-byte header

	header := make([]byte, 10)

	copy(header[0:4], magic)

	header[4] = version
	header[5] = encryptionFlag

	// Store message length as big-endian uint32

	binary.BigEndian.PutUint32(
		header[6:10],
		uint32(len(messageBytes)),
	)

	payload := append(header, messageBytes...)

	return string(payload), nil
}
