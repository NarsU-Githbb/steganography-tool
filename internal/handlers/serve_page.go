package handlers

import (
	"html/template"
	"log"
	"net/http"
)

func ServePage(w http.ResponseWriter, r *http.Request, useCompression bool, useSubstitution bool) {

	tmpl, err := template.ParseFiles("webpage/index.html")
	if err != nil {
		log.Println("Failed to load layout", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := struct {
		UseCompression  bool
		UseSubstitution bool
	}{
		UseCompression:  useCompression,
		UseSubstitution: useSubstitution,
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		log.Println("Failed to execute template", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
