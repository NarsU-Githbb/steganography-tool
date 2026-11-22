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

//need to check the filesize if it's okay & then use the huffman coding


