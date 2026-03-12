package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/sashabaranov/go-openai"
)

// AgentQueryRequest is the request for POST /v1/agent/query
type AgentQueryRequest struct {
	Query  string `json:"query"`
	UserID string `json:"user_id"`
}

// AgentQueryResponse is the response for POST /v1/agent/query
type AgentQueryResponse struct {
	Response string `json:"response"`
	Agent    string `json:"agent"`
}

// HandleAgentQuery handles POST /v1/agent/query - the LLM agent endpoint for balance queries
func (s *Server) HandleAgentQuery(w http.ResponseWriter, r *http.Request) {
	var req AgentQueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if req.UserID == "" {
		req.UserID = "default"
	}

	// Fetch balance from mock data
	acc := s.mockData.GetBalance(req.UserID)
	if acc == nil {
		http.Error(w, "Account not found", http.StatusNotFound)
		return
	}

	// Generate LLM response
	response, err := s.generateBalanceResponse(req.Query, acc.Balance)
	if err != nil {
		http.Error(w, "LLM error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	resp := AgentQueryResponse{
		Response: response,
		Agent:    "account",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// generateBalanceResponse uses LLM to generate a natural language response
func (s *Server) generateBalanceResponse(query string, balance float64) (string, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		// Fallback response if no API key
		return fmt.Sprintf("Your current balance is ฿%.2f", balance), nil
	}

	client := openai.NewClient(apiKey)

	prompt := fmt.Sprintf(`You are a helpful banking assistant.

User asked: "%s"
Account balance: ฿%.2f

Respond naturally and concisely.`, query, balance)

	resp, err := client.CreateChatCompletion(
		context.Background(),
		openai.ChatCompletionRequest{
			Model: "gpt-4.1-nano",
			Messages: []openai.ChatCompletionMessage{
				{
					Role:    openai.ChatMessageRoleUser,
					Content: prompt,
				},
			},
			Temperature: 0.3,
		},
	)

	if err != nil {
		// Fallback on error
		return fmt.Sprintf("Your current balance is ฿%.2f", balance), nil
	}

	if len(resp.Choices) > 0 {
		return resp.Choices[0].Message.Content, nil
	}

	return fmt.Sprintf("Your current balance is ฿%.2f", balance), nil
}

