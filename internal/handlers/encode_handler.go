package handlers

import (

    "fmt"
    "io"
    "log"
    "mime"
    "net/http"
    "html/template"
    "path/filepath"

)

type LSBMethod struct {
	UseSubstitutionFlag bool
    UseCompressionFlag bool
}

func LSBm(method bool, compression bool) *LSBMethod {
return &LSBMethod{
	UseSubstitutionFlag: method,
    UseCompressionFlag: compression,
    } 
}

func (m *LSBMethod) Encoding(w http.ResponseWriter, r *http.Request) {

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

    fileType, err := Validate(fileBytes)
if err != nil {
    http.Error(w, "Unsupported file type",
        http.StatusBadRequest)
    return
}


  msg := r.FormValue("secretMessage")

        if msg == "" {
        http.Error(w, "Secret message cannot be empty", http.StatusBadRequest)
        return
    }

password := r.FormValue("password")

var passwordCheck bool
var stegReadyMSG string 

if password != "" {
    passwordCheck = true
}

if passwordCheck == true {
stegReadyMSG, err = passwordEncryption(msg, password)
 if err != nil {
        http.Error(w, "password encyption failed!",
            http.StatusInternalServerError)
        return
    }

} else if passwordCheck == false {
stegReadyMSG = msg

}

var compressed_msg string

if m.UseCompressionFlag {
compressed_msg = UseStaticDictionaryCompression(stegReadyMSG)  
} else {
 compressed_msg = stegReadyMSG   
}

payload, err := AddMagicHeader(compressed_msg, passwordCheck)

if err != nil {
    http.Error(w, "Failed to construct payload",
        http.StatusInternalServerError)
    return
}

var stegImageBytes []byte

switch fileType {

case "png":

if m.UseSubstitutionFlag {
    stegImageBytes, err = EncodeMessagePNGSubs(fileBytes, payload)
	} else {
		stegImageBytes, err = EncodeMessagePNG(fileBytes, payload)
	}

case "wav":
    if m.UseSubstitutionFlag {
        stegImageBytes, err = EncodeMessageWAVSubs(fileBytes, payload)
    } else {
        stegImageBytes, err = EncodeMessageWAV(fileBytes, payload)
    }

case "jpeg":
    stegImageBytes, err = EncodeMessageJPEG(fileBytes, payload)

default:
    http.Error(w, "Unsupported file type", http.StatusBadRequest)
    return
}
	if err != nil {
		http.Error(w, "Encoding failed", http.StatusInternalServerError)
		return
	}

//file name logic & file output stuff

    origFilename := fileHeader.Filename 
    ext := filepath.Ext(origFilename)   
    baseName := strings.TrimSuffix(origFilename, ext)
downloadName := baseName + "_steg" + ext
if strings.HasSuffix(baseName, "_steg") {
	downloadName = baseName + ext
}
contentType := http.DetectContentType(stegImageBytes)
    w.Header().Set("Content-Type", contentType)
    w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", downloadName))
    w.Write(stegImageBytes)
}