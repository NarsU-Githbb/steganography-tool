package payload

import (
	"errors"
	"fmt"
)

func ParseMagicHeader(msg string) (string, bool, error) {

	// Minimum header size: 6 bytes
	if len(msg) < 6 {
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
	password := magic[5]
	var passwordCheck bool

	if password == 1 {
		passwordCheck = true
	} else {
		passwordCheck = false
		return "", false, errors.New("invalid encryption flag")
	}

	new_msg := msg[6:]
	return new_msg, passwordCheck, nil

}
