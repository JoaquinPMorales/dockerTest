package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type CountResult struct {
	Words *int `json:"words"`
}

// Reusing same http client
var client = &http.Client{Timeout: 3 * time.Second}

func count(w http.ResponseWriter, req *http.Request) {

	// Send the request to the Cpp worker
	resp, err := client.Post("http://worker:8081/count", "text/plain", req.Body)
	if err != nil {
		// Handle the error
		http.Error(w, "Could not reach the worker", http.StatusBadGateway)
		return
	}

	// With defer here we are remembering to close the body(comm stream) later on
	defer resp.Body.Close()

	// Handling if worker returns a non OK status, so we do not have to decode JSON
	if resp.StatusCode != http.StatusOK {
		log.Printf("Worker returned HTTP code %d", resp.StatusCode)
		http.Error(w, "Worker returned an unexpected status", http.StatusBadGateway)
		return
	}

	// Try to decode the JSON response from Cpp worker app
	var result CountResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("Decode worker response: %v", err)
		http.Error(w, "Worker returned an invalid JSON", http.StatusBadGateway)
		return
	}

	// Checking JSON is not empty
	if result.Words == nil || *result.Words < 0 {
		http.Error(w, "Worker returned an invalid word count", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}

func health(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func main() {

	http.HandleFunc("POST /count", count)
	http.HandleFunc("GET /health", health)

	http.ListenAndServe(":8080", nil)
}
