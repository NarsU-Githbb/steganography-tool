package handlers

import (


)

func Validate(file []bytes) string, error {
    
	if len(file) == 0 {
        return "", fmt.Errorf("empty file")
    }

    contentType := http.DetectContentType(file)

    switch contentType {

    case "image/png":
        return "png", nil

    case "image/jpeg":
        return "jpeg", nil

    case "audio/wave",
         "audio/wav",
         "audio/x-wav":
        return "wav", nil

    default:
        return "", fmt.Errorf("unsupported file type: %s", contentType)
    }
}

func CheckCapacity(fileBytes []byte, message string, fileType string) error {
    // Calculate available embedding capacity
    // Compare it against the message size
    // Return an error if the message doesn't fit
}


