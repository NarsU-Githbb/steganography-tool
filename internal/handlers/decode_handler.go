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
password := r.FormValue("password")

 switch fileType {

    case "png":

		secretMessage, err = DecodeMessagePNG(fileBytes)


    case "jpeg":

        secretMessage, err = DecodeMessageJPEG(fileBytes)

      case "wav":

            secretMessage, err = DecodeMessageWAV(fileBytes)
        }
    default:
        http.Error(w, "Unsupported file type", http.StatusBadRequest)
        return
    }

    if err != nil {
        http.Error(w, "Decoding failed", http.StatusInternalServerError)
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

var finalMessage string

if m.UseCompressionFlag {
finalMessage = UseStaticDictionaryDecompression(trueMessage)  
} else {
 finalMessage = trueMessage   
}


  w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.Write([]byte(finalMessage))

}