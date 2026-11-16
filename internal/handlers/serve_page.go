package handlers

import (


 "html/template"
    "log"
    "net/http"
)


func ServePage(w http.ResponseWriter, r *http.Request) {

    tmpl, err := template.ParseFiles("/webpage/index.html")
    if err != nil {
        log.Println("Failed to load layout", err)
        http.Error(w, "Internal Server Error", http.StatusInternalServerError)
        return
    }

    tmpl.Execute(w, nil)
}