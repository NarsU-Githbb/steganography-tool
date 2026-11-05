package main

import (
	"log"
	"net/http"
	"os"
)

//optional feature that changes the lsb method to more simpler one - just so I can 
// experiment with histograms & steganalysis.

var Optional_lsb = flag.Bool("subs", false, "Uses a Simple LSB Substitution as default.")

func main() {

	flag.Parse()

	// Docker assign the port dynamically.

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("./webpage"))
	mux.Handle("/", fs)

	mux.HandleFunc("/encode", func(w http.ResponseWriter, r *http.Request) {
		method := "matching"
		if *Optional_lsb { 
			method = "substitution"
		}
		
		log.Printf("Processing encoding request using global method: %s", method)
	})

//mux.handler functions here

	log.Println("Server running on http://localhost:" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}