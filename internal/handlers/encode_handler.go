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
/* 

func ServePage(w http.ResponseWriter, r *http.Request) {

    tmpl, err := template.ParseFiles("../webpage/index.html")
    if err != nil {
        log.Println("Failed to load layout", err)
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }

    validatedTMPL, err := validate(tmpl)
    if err != nil {
        log.Println("Template validation failed:", err)
        http.Error(w, "Template validation failed", http.StatusInternalServerError)
         return
    }

    validatedTMPL.Execute(w, nil)
}
*/ 

func Encoding(w http.ResponseWriter, r *http.Request) { 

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

  msg := r.FormValue("secretMessage")

        if msg == "" {
        http.Error(w, "Secret message cannot be empty", http.StatusBadRequest)
        return
    }

password := r.FormValue("password")

var passwordCheck bool
if password != "" {
    passwordCheck = true
}

var stegReadyMSG string 

if passwordCheck == true {
stegReadyMSG = passwordEncryption(msg, password)

} else if passwordCheck == false {
stegReadyMSG = msg

}


  
var stegImageBytes []byte
var err error

// Determine LSB Method from your program's startup flags

    if UseSubstitutionFlag == true { 
      stegImageBytes, err = EncodeMessageSubs(fileBytes, stegReadyMSG)
    if err != nil {
        http.Error(w, "Encoding failed", http.StatusInternalServerError)
        return
    }

 } else {

   stegImageBytes, err = EncodeMessageDef(fileBytes, stegReadyMSG)
    if err != nil {
        http.Error(w, "Encoding failed", http.StatusInternalServerError)
        return
    }
}

    origFilename := fileHeader.Filename 
    ext := filepath.Ext(origFilename)   
    baseName := origFilename[:len(origFilename)-len(ext)]
    downloadName := baseName + "_steg" + ext

    w.Header().Set("Content-Type", "image/png")
    w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", downloadName))
    w.Write(stegImageBytes)
}