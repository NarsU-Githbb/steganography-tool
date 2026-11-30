package payload

import (
	"encoding/binary"
	"errors"
	"fmt"
)

func ParseMagicHeader(msg string) (string, bool, error) {

	// Minimum header size: 10 bytes

	if len(msg) < 10 {
		return "", false, errors.New("payload too short")
	}

	magic := msg[:4]

	if magic != "INVB" {
		return "", false, fmt.Errorf("Header not matching!")
	}

	version := msg[4]

	if version != 1 {
		return "", false, errors.New("unsupported payload version")
	}

	password := msg[5]
	var passwordCheck bool

	switch password {
	case 0:
		passwordCheck = false

	case 1:
		passwordCheck = true

	default:
		return "", false, errors.New("invalid encryption flag")
	}

	// Read message length

	messageLength := binary.BigEndian.Uint32(
		[]byte(msg[6:10]),
	)

	// Verify payload length

	if uint64(messageLength) > uint64(len(msg)-10) {
		return "", false, fmt.Errorf("incomplete payload: expected %d bytes, got %d",
			messageLength, len(msg)-10)
	}

	// Extract exact message bytes

	newMessage := msg[10 : 10+int(messageLength)]

	return newMessage, passwordCheck, nil
}
