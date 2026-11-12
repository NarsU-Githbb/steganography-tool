package password 

import (
"golang.org/x/crypto/argon2"
"golang.org/x/crypto/chacha20poly1305"
"fmt"
"crypto/rand"
"encoding/base64"

)

func parsePayload() {

decodedPayload, err := base64.StdEncoding.DecodeString(extractedMessage)
if err != nil {
    return nil, err
}

}

func decryptMessage() {


}

func passwordDecryption() {


}