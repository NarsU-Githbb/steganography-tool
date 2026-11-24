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

type HistogramResponse struct {
	FileType string  `json:"file_type"`
	Labels   []string `json:"labels"` // e.g. ["Red", "Green", "Blue"] or ["PCM Low-Byte"]
	Series   [][]int  `json:"series"` // One 256-bin array per channel/series
}

func Histogram(w http.ResponseWriter, r *http.Request) {

if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 6<<20)

	if err := r.ParseMultipartForm(6 << 20); err != nil {
		http.Error(w, "Invalid multipart form", http.StatusBadRequest)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	// Match your frontend FormData key
file, fileHeader, err := r.FormFile("file") 
	if err != nil {
		http.Error(w, "Failed to retrieve uploaded file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	if fileHeader.Size > 5*1024*1024 {
		http.Error(w, "File exceeds 5MB limit", http.StatusBadRequest)
		return
	}

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Error reading file bytes", http.StatusInternalServerError)
		return
	}

	fileType, err := Validate(fileBytes)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnsupportedMediaType)
		return
	}

var resp HistogramResponse 
	resp.FileType = fileType
switch fileType {
	case "png", "jpeg":
		resp, err = buildImageHistogram(fileBytes, fileType)
	case "wav":
		resp, err = buildWavHistogram(fileBytes)
	}
	
	if err != nil {
		http.Error(w, "Analysis failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
	
}
