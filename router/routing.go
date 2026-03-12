package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.temporal.io/sdk/client"
)

const (
	accountAgentURL   = "http://localhost:8082"
	transferAgentURL  = "http://localhost:8087"
	temporalTaskQueue = "transfer-queue"
)

// Router handles routing decisions
type Router struct {
	sessions   *SessionManager
	classifier *Classifier
	temporal   client.Client
}

// NewRouter creates a new router
func NewRouter(sessions *SessionManager, classifier *Classifier) *Router {
	// Try to connect to Temporal
	c, err := client.Dial(client.Options{
		HostPort: "localhost:8233",
	})
	if err != nil {
		fmt.Printf("Warning: Could not connect to Temporal: %v\n", err)
	}

	return &Router{
		sessions:   sessions,
		classifier: classifier,
		temporal:   c,
	}
}

// RouteResult holds the result of routing
type RouteResult struct {
	Response string `json:"response"`
	Intent   string `json:"intent,omitempty"`
	Routing  string `json:"routing,omitempty"`
}

// Route routes a message to the appropriate handler
func (r *Router) Route(conversationID, userID, message string) (*RouteResult, error) {
	session := r.sessions.GetOrCreate(conversationID, userID)

	// If waiting for transfer agent, continue that conversation
	if session.WaitingAgent == "transfer" {
		return r.routeToTransferAgent(session, message)
	}

	// Classify intent
	classification, err := r.classifier.Classify(message)
	if err != nil {
		return nil, err
	}

	session.Intent = classification.Intent

	// Merge new slots with existing
	for k, v := range classification.Slots {
		session.CollectedSlots[k] = v
	}

	switch classification.Intent {
	case "CHECK_BALANCE":
		return r.routeToAccountAgent(session, message)
	case "TRANSFER_MONEY":
		return r.handleTransferIntent(session, message)
	default:
		return &RouteResult{
			Response: "I'm not sure what you want to do. You can check your balance or transfer money.",
			Intent:   classification.Intent,
			Routing:  "UNKNOWN",
		}, nil
	}
}

// routeToAccountAgent routes to the Account Agent for balance queries
func (r *Router) routeToAccountAgent(session *Session, query string) (*RouteResult, error) {
	reqBody, _ := json.Marshal(map[string]string{
		"query":   query,
		"user_id": session.UserID,
	})

	resp, err := http.Post(accountAgentURL+"/v1/agent/query", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	// Clear session after successful balance check
	r.sessions.Clear(session.ConversationID)

	return &RouteResult{
		Response: result.Response,
		Intent:   "CHECK_BALANCE",
		Routing:  "ACCOUNT_AGENT",
	}, nil
}

// handleTransferIntent handles transfer money intent
func (r *Router) handleTransferIntent(session *Session, message string) (*RouteResult, error) {
	// Check if we have all required slots for hot path
	_, hasPayeeID := session.CollectedSlots["payee_id"]
	_, hasAmount := session.CollectedSlots["amount"]

	if hasPayeeID && hasAmount {
		// All slots present, trigger hot path
		return r.triggerHotPath(session)
	}

	// Missing slots, route to Transfer Agent (cold path)
	return r.routeToTransferAgent(session, message)
}

// routeToTransferAgent routes to the Transfer Agent for slot collection
func (r *Router) routeToTransferAgent(session *Session, message string) (*RouteResult, error) {
	reqBody, _ := json.Marshal(map[string]interface{}{
		"query":           message,
		"user_id":         session.UserID,
		"conversation_id": session.ConversationID,
		"session": map[string]interface{}{
			"intent":          "TRANSFER_MONEY",
			"collected_slots": session.CollectedSlots,
		},
	})

	resp, err := http.Post(transferAgentURL+"/v1/agent/query", "application/json", bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Action         string                 `json:"action"`
		Message        string                 `json:"message"`
		UpdatedSlots   map[string]interface{} `json:"updated_slots"`
		HotPathCommand *struct {
			Slots map[string]interface{} `json:"slots"`
		} `json:"hot_path_command,omitempty"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	// Update session with new slots
	for k, v := range result.UpdatedSlots {
		session.CollectedSlots[k] = v
	}

	// Check if ready for hot path
	if result.Action == "READY_FOR_HOT_PATH" && result.HotPathCommand != nil {
		// Update slots from hot path command
		for k, v := range result.HotPathCommand.Slots {
			session.CollectedSlots[k] = v
		}
		return r.triggerHotPath(session)
	}

	// Still collecting, mark as waiting for transfer agent
	session.WaitingAgent = "transfer"
	session.Status = "collecting"
	r.sessions.Update(session)

	return &RouteResult{
		Response: result.Message,
		Intent:   "TRANSFER_MONEY",
		Routing:  "TRANSFER_AGENT",
	}, nil
}

// triggerHotPath triggers the Temporal workflow for transfer
func (r *Router) triggerHotPath(session *Session) (*RouteResult, error) {
	if r.temporal == nil {
		return &RouteResult{
			Response: "Transfer service is unavailable. Please try again later.",
			Intent:   "TRANSFER_MONEY",
			Routing:  "ERROR",
		}, nil
	}

	// Extract slots
	amount, _ := session.CollectedSlots["amount"].(float64)
	payeeID, _ := session.CollectedSlots["payee_id"].(string)
	_ = session.CollectedSlots["payee_name"] // payeeName used for display in workflow

	// Create idempotency key
	idempotencyKey := fmt.Sprintf("%s-%d", session.ConversationID, time.Now().UnixNano())

	// Start workflow
	workflowOptions := client.StartWorkflowOptions{
		ID:        fmt.Sprintf("transfer-%s", idempotencyKey),
		TaskQueue: temporalTaskQueue,
	}

	input := map[string]interface{}{
		"user_id":         session.UserID,
		"amount":          amount,
		"payee_id":        payeeID,
		"idempotency_key": idempotencyKey,
	}

	we, err := r.temporal.ExecuteWorkflow(context.Background(), workflowOptions, "TransferWorkflow", input)
	if err != nil {
		return &RouteResult{
			Response: fmt.Sprintf("Failed to start transfer: %v", err),
			Intent:   "TRANSFER_MONEY",
			Routing:  "ERROR",
		}, nil
	}

	// Wait for result
	var output struct {
		Success       bool   `json:"success"`
		TransactionID string `json:"transaction_id"`
		Message       string `json:"message"`
	}
	if err := we.Get(context.Background(), &output); err != nil {
		return &RouteResult{
			Response: fmt.Sprintf("Transfer failed: %v", err),
			Intent:   "TRANSFER_MONEY",
			Routing:  "ERROR",
		}, nil
	}

	// Clear session after transfer
	r.sessions.Clear(session.ConversationID)

	if output.Success {
		return &RouteResult{
			Response: fmt.Sprintf("✅ %s (Transaction ID: %s)", output.Message, output.TransactionID),
			Intent:   "TRANSFER_MONEY",
			Routing:  "HOT_PATH",
		}, nil
	}

	return &RouteResult{
		Response: fmt.Sprintf("❌ Transfer failed: %s", output.Message),
		Intent:   "TRANSFER_MONEY",
		Routing:  "HOT_PATH",
	}, nil
}
