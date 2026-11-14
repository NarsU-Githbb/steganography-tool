package password 

import (
"golang.org/x/crypto/argon2"
"golang.org/x/crypto/chacha20poly1305"
"fmt"
"crypto/rand"
"encoding/base64"

)

func SaltRandomizer() ([]byte, error) { 

salt := make([]byte, 16)
_, err := rand.Read(salt)
	if err != nil {
		  return nil, err
	}

    return salt, nil
}

func IVRandomizer() ([]byte, error) { 

iv := make([]byte, 12)
_, err := rand.Read(iv)
	if err != nil {
		return nil, err
	}

    return iv, nil
}

func EncryptionKey(password string, salt []byte) ([]byte, error) {


   if len(salt) != 16 {
        return nil, fmt.Errorf("invalid salt length")
    }	

time := uint32(2) //Number of iterations
memory := uint32(2 * 1024 * 1024) //2GB RAM used
threads := uint8(4) // Number of parallel processing lanes
keyLen := uint32(32) //32 bytes recommended for ChaCha20-Poly1305.

key := argon2.IDKey([]byte(password), salt, time, memory, threads, keyLen)
return key, nil

}

func constructMessage(key, iv []byte, msg string) ([]byte, error) {

    /* Initialize ChaCha20-Poly1305 authenticated encryption.

    ChaCha20-Poly1305 combines two cryptographic algorithms:

    1. ChaCha20: Encrypts the original message.
    2. Poly1305: Generates an authentication tag to verify
       the integrity and authenticity of the encrypted message.
    */

	  if len(iv) != 12 {
        return nil, fmt.Errorf("invalid iv length")
    }

	cipher, err := chacha20poly1305.New(key)
    if err != nil {
        return nil, err
    }



    ciphertext := cipher.Seal(
        nil,
        iv,
        []byte(msg),
        nil,
    )

/* returns : 
nil - Destination buffer for the encrypted output
iv -Nonce used for encryption
[]byte(msg) - Original message converted into bytes
nil -Additional authenticated data (AAD), currently unused */

    return ciphertext, nil

}

func PasswordEncryption(msg string, password string) (string, error) {

salt, err := SaltRandomizer() //16 byte salt
	if err != nil {
		return nil, err
	}

key, err := EncryptionKey(password, salt)
if err != nil {
		return nil, err
	}	

IV, err := IVRandomizer() //12 byte IV string
	if err != nil {
		return nil, err
	}


encrypted_msg, err := ConstructMessage(key, iv, msg)
if err != nil {
		return nil, err
	}

payload := string(bytes.Join([][]byte{salt, IV, encrypted_msg}, nil))
encodedPayload := base64.StdEncoding.EncodeToString(payload)

return encodedPayload, nil

}







