package main

import (
	"flag"
	"invisibits/internal/handlers"
	"log"
	"net/http"
	"os"
)

//optional feature that changes the lsb method to more simpler one - just so I can
// experiment with histograms & steganalysis.

var Optional_lsb = flag.Bool("subs", false, "Uses a Simple LSB Substitution as default.")
var Compressing = flag.Bool("comp", false, "uses text compression feature.")

func main() {

	flag.Parse()
	use_method := handlers.LSBm(*Optional_lsb, *Compressing)

	// Docker assign the port dynamically.

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	mux.Handle("/webpage/", http.StripPrefix("/webpage/", http.FileServer(http.Dir("webpage"))))
	mux.HandleFunc("/", handlers.ServePage)
	mux.HandleFunc("/encode", use_method.Encoding)
	mux.HandleFunc("/decode", use_method.Decoding)
	mux.HandleFunc("/histogram", handlers.Histogram)
	http.HandleFunc("/compression-stats", handlers.CompressionStatsHandler)

	//mux.handler functions here

	log.Println("Server running on http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
