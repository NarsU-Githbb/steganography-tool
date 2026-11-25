package handlers

import 

"net/http"


func CompressionStatsHandler(w http.ResponseWriter, r *http.Request) {
    msg := r.URL.Query().Get("msg")

    stats := compression.TestCompression(msg)

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(stats)
}