package main

import (
	"flag"
	"invisibits/internal/handlers"
	"log"
	"net/http"
	"os"
	"time"
)

var Optional_lsb = flag.Bool("subs", false, "Uses a Simple LSB Substitution as default.")
var Compressing = flag.Bool("comp", false, "uses text compression feature.")

func main() {

	flag.Parse()
	use_method := handlers.LSBm(*Optional_lsb, *Compressing)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	mux.Handle("/webpage/", http.StripPrefix("/webpage/", http.FileServer(http.Dir("webpage"))))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handlers.ServePage(w, r, use_method.UseCompressionFlag, use_method.UseSubstitutionFlag)
	})
	mux.HandleFunc("/encode", use_method.Encoding)
	mux.HandleFunc("/decode", use_method.Decoding)
	mux.HandleFunc("/histogram", handlers.Histogram)
	mux.HandleFunc("/compression-stats", handlers.CompressionStatsHandler)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("Server running on http://localhost:" + port)
	log.Fatal(server.ListenAndServe())
}
