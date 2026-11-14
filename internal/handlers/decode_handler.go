package handlers

import (

"io"
"net/http"
)

func (m *LSBMethod)Decoding(w http.ResponseWriter, r *http.Request) {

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

    file, fileHeader, err := r.FormFile("image")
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

var secretMessage string
password := r.FormValue("password")

if m.UseSubstitutionFlag {
    secretMessage, err = DecodeMessageSubs(fileBytes)
	} else {
		secretMessage, err = DecodeMessageDef(fileBytes)
	}

	if err != nil {
		http.Error(w, "decoding failed", http.StatusInternalServerError)
		return
	}

headerless_message, passwordCheck, err := ParseMagicHeader(secretMessage)	
if err != nil {
		http.Error(w, "Magic Header not found or missing!", http.StatusInternalServerError)
		return
	}

var TrueMessage string

    // Decrypt if password protection was enabled
    if passwordCheck == true {
        if password == "" {
            http.Error(w, "Password is required", http.StatusBadRequest)
            return
        }

TrueMessage, err := passwordDecryption(headerless_message, password)	
if err != nil {
        http.Error(w, "password decryption failed!",
            http.StatusInternalServerError)
			return 

} else if passwordCheck == false {
TrueMessage = headerless_message

}

  w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.Write([]byte(trueMessage))

}