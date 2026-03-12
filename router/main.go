package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

// ChatRequest is the request body for POST /v1/chat
type ChatRequest struct {
	Message        string `json:"message"`
	ConversationID string `json:"conversation_id,omitempty"`
	UserID         string `json:"user_id,omitempty"`
}

// ChatResponse is the response body for POST /v1/chat
type ChatResponse struct {
	Response       string `json:"response"`
	ConversationID string `json:"conversation_id"`
	Intent         string `json:"intent,omitempty"`
	Routing        string `json:"routing,omitempty"`
}

// Server holds dependencies
type Server struct {
	router *Router
}

func main() {
	// Initialize components
	sessions := NewSessionManager()
	classifier := NewClassifier()
	router := NewRouter(sessions, classifier)

	server := &Server{router: router}

	// Serve static files
	staticDir := filepath.Join(".", "static")
	if _, err := os.Stat(staticDir); os.IsNotExist(err) {
		os.MkdirAll(staticDir, 0755)
	}
	fs := http.FileServer(http.Dir(staticDir))

	// Routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
			return
		}
		fs.ServeHTTP(w, r)
	})

	http.HandleFunc("/v1/chat", server.handleChat)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	log.Println("Router starting on :8081")
	log.Println("Web UI available at http://localhost:8081")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatal(err)
	}
}

// handleChat handles POST /v1/chat
func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Generate conversation ID if not provided
	if req.ConversationID == "" {
		req.ConversationID = uuid.New().String()
	}
	if req.UserID == "" {
		req.UserID = "user123"
	}

	// Route the message
	result, err := s.router.Route(req.ConversationID, req.UserID, req.Message)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := ChatResponse{
		Response:       result.Response,
		ConversationID: req.ConversationID,
		Intent:         result.Intent,
		Routing:        result.Routing,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

