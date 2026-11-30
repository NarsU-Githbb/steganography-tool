package handlers

import (
	"invisibits/internal/compression"
	"invisibits/internal/password"
	"invisibits/internal/payload"
	"invisibits/internal/steg/jpeg"
	"invisibits/internal/steg/png"
	"invisibits/internal/steg/wav"
	"io"
	"net/http"
)

func (m *LSBMethod) Decoding(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)

	err := r.ParseMultipartForm(6 << 20)
	if err != nil {
		http.Error(w, "Invalid multipart form",
			http.StatusBadRequest)
		return
	}

	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to retrieve uploaded file",
			http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Check file size (5MB maximum)

	if fileHeader.Size > 5*1024*1024 {
		http.Error(w, "File exceeds 5MB limit",
			http.StatusBadRequest)
		return
	}

	// Read file contents

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read uploaded file",
			http.StatusInternalServerError)
		return
	}

	// Identify file type

	fileType, err := Validate(fileBytes)
	if err != nil {
		http.Error(w, "Unsupported file type", http.StatusBadRequest)
		return
	}

	var secretMessage string
	inputPassword := r.FormValue("password")

	//guide to decode message function depending on filetype

	switch fileType {

	case "png":

		secretMessage, err = png.DecodeMessagePNG(fileBytes)

		// ABLE THE CODE BELOW FOR TEXT COMPRESSION TESTING:

		/*if err == nil {
			log.Printf("Extracted message size: %d bytes", len(secretMessage))
		} */

	case "jpeg":

		secretMessage, err = jpeg.DecodeMessageJPEG(fileBytes)

		// ABLE THE CODE BELOW FOR TEXT COMPRESSION TESTING:

		/*if err == nil {
			log.Printf("Extracted message size: %d bytes", len(secretMessage))
		} */

	case "wav":

		secretMessage, err = wav.DecodeMessageWAV(fileBytes)

		// ABLE THE CODE BELOW FOR TEXT COMPRESSION TESTING:

		/*if err == nil {
			log.Printf("Extracted message size: %d bytes", len(secretMessage))
		} */

	default:
		http.Error(w, "Unsupported file type", http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, "Decoding failed", http.StatusInternalServerError)
		return
	}

	//Check the magic header

	headerless_message, passwordCheck, err := payload.ParseMagicHeader(secretMessage)
	if err != nil {
		http.Error(w, "Magic Header not found or missing!", http.StatusInternalServerError)
		return
	}

	var trueMessage string

	// Decrypt message if password protection was enabled

	if passwordCheck == true {
		if inputPassword == "" {
			http.Error(w, "Password is required", http.StatusBadRequest)
			return
		}

		trueMessage, err = password.PasswordDecryption(headerless_message, inputPassword)
		if err != nil {
			http.Error(w, "password decryption failed!",
				http.StatusInternalServerError)
			return

		}
	} else if passwordCheck == false {
		trueMessage = headerless_message

	}

	var finalMessage string

	//Decompress text if text compression was used (& flag abled)

	if m.UseCompressionFlag {
		finalMessage = compression.UseStaticDictionaryDecompression(trueMessage)
	} else {
		finalMessage = trueMessage
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(finalMessage))

}
