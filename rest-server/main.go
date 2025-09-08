package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type BenchmarkRequest struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Timestamp int64  `json:"timestamp"`
	Data      []byte `json:"data"`
}

type BenchmarkResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Timestamp int64  `json:"timestamp"`
	Data      []byte `json:"data"`
	Success   bool   `json:"success"`
}

func benchmarkHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req BenchmarkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	response := BenchmarkResponse{
		ID:        req.ID,
		Name:      req.Name,
		Timestamp: req.Timestamp,
		Data:      req.Data,
		Success:   true,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

func main() {
	http.HandleFunc("/benchmark", benchmarkHandler)
	http.HandleFunc("/health", healthHandler)

	port := ":8080"
	fmt.Printf("REST server listening on port %s\n", port)
	
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}