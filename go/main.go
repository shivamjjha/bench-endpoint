package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func getRoot(w http.ResponseWriter, r *http.Request) {
	// fmt.Printf("got / request\n")

	// Set Content-Type to application/json
	w.Header().Set("Content-Type", "application/json")

	// Create a struct or map to hold your JSON data
	response := map[string]string{
		"hello": "world",
	}

	// Encode and write JSON response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
	}
}

func getHello(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("got /hello request\n")
	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte("Hello, HTTP!\n"))
}

func main() {
	http.HandleFunc("/", getRoot)
	http.HandleFunc("/hello", getHello)

	err := http.ListenAndServe(":3333", nil)
	if err != nil {
		fmt.Printf("Server failed to start: %v\n", err)
	}
}
