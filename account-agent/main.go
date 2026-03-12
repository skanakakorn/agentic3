package main

import (
	"log"
	"net/http"
)

// Server holds the HTTP server dependencies
type Server struct {
	mockData *MockData
}

func main() {
	// Initialize mock data
	mockData := NewMockData()

	// Create server
	server := &Server{mockData: mockData}

	// Start Temporal worker
	if err := StartWorker(mockData); err != nil {
		log.Printf("Warning: Failed to start Temporal worker: %v", err)
		log.Println("Continuing without Temporal worker...")
	}

	// Setup routes
	http.HandleFunc("/v1/agent/query", server.HandleAgentQuery)
	http.HandleFunc("/v1/skills/balance", server.HandleGetBalance)
	http.HandleFunc("/v1/skills/limits", server.HandleGetLimits)
	http.HandleFunc("/v1/skills/payee/list", server.HandleListPayees)
	http.HandleFunc("/v1/skills/payee/resolve", server.HandleResolvePayee)
	http.HandleFunc("/v1/skills/transfer/execute", server.HandleExecuteTransfer)

	// Health check
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	log.Println("Account Agent starting on :8082")
	if err := http.ListenAndServe(":8082", nil); err != nil {
		log.Fatal(err)
	}
}
