package payload

import (

	"errors"

)

func ParseMagicHeader(msg string) (string, bool, error)	{

  // Minimum header size: 6 bytes
    if len(msg) < 6 {
        return "", false, errors.New("payload too short")
    }

magic := msg[:4]

if magic != "INVB" {
	fmt.Println("Header not matching!")
return nil, error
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
 } else {
        return "", false, errors.New("invalid encryption flag")
}

new_msg := msg[6:]
return new_msg, passwordCheck, nil

}