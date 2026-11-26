package password

import (
	"encoding/base64"
	"errors"

	"golang.org/x/crypto/chacha20poly1305"
)

func parsePayload(msg string, password string) ([]byte, error) {

	//might not be needed if steg / decode goes ahead first
	decodedPayload, err := base64.StdEncoding.DecodeString(msg)
	if err != nil {
		return nil, err
	}

	min := 44
	if len(decodedPayload) < min {
		return nil, errors.New("payload too short")
	}

	salt := decodedPayload[:16]
	iv := decodedPayload[16:28]
	ciphertextWithTag := decodedPayload[28:]

	key, err := EncryptionKey(password, salt)
	if err != nil {
		return nil, err
	}

	cipher, err := chacha20poly1305.New(key)
	if err != nil {
		return nil, err
	}

	// Automatically splits and verifies the 16-byte Poly1305 tag at the end
	plaintext, err := cipher.Open(nil, iv, ciphertextWithTag, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil

}

func PasswordDecryption(msg string, password string) (string, error) {

	plaintextBytes, err := parsePayload(msg, password)
	if err != nil {
		return "", err
	}

	originalMsg := string(plaintextBytes)
	return originalMsg, nil

}
