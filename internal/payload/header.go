package payload

//adds fingerprint that tells browser if the message is password encrypted

func AddMagicHeader(message string, encrypted bool) (string, error) {

    magic := "INVB"
    version := byte(1)

    var encryptionFlag byte

    if encrypted {
        encryptionFlag = 1
    }

    header := []byte{
        version,
        encryptionFlag,
    }

    payload := append([]byte(magic), header...)
    payload = append(payload, []byte(message)...)

    return string(payload), nil
}