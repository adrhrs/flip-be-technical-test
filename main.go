package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// PingHandler handles the /ping endpoint
func PingHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(struct {
		Message string `json:"message"`
	}{
		Message: "pong",
	})
}

func main() {
	// Register the ping handler
	http.HandleFunc("/ping", PingHandler)

	// Start server
	fmt.Println("Starting HTTP server on :8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
