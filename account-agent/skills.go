package main

import (
	"encoding/json"
	"net/http"
)

// BalanceResponse is the response for GET /v1/skills/balance
type BalanceResponse struct {
	AccountID        string  `json:"account_id"`
	AvailableBalance float64 `json:"available_balance"`
	Currency         string  `json:"currency"`
}

// LimitsResponse is the response for GET /v1/skills/limits
type LimitsResponse struct {
	DailyLimit float64 `json:"daily_limit"`
	UsedToday  float64 `json:"used_today"`
	Remaining  float64 `json:"remaining"`
}

// ResolvePayeeRequest is the request for POST /v1/skills/payee/resolve
type ResolvePayeeRequest struct {
	UserID string `json:"user_id"`
	Query  string `json:"query"`
}

// PayeeInfo is the payee information in resolve response
type PayeeInfo struct {
	PayeeID       string `json:"payee_id"`
	Name          string `json:"name"`
	AccountNumber string `json:"account_number"`
	BankName      string `json:"bank_name"`
}

// ResolvePayeeResponse is the response for POST /v1/skills/payee/resolve
type ResolvePayeeResponse struct {
	Resolved bool       `json:"resolved"`
	Payee    *PayeeInfo `json:"payee,omitempty"`
	Message  string     `json:"message,omitempty"`
}

// ListPayeesResponse is the response for GET /v1/skills/payee/list
type ListPayeesResponse struct {
	Payees []PayeeInfo `json:"payees"`
}

// ExecuteTransferRequest is the request for POST /v1/skills/transfer/execute
type ExecuteTransferRequest struct {
	UserID         string  `json:"user_id"`
	PayeeID        string  `json:"payee_id"`
	Amount         float64 `json:"amount"`
	IdempotencyKey string  `json:"idempotency_key"`
}

// ExecuteTransferResponse is the response for POST /v1/skills/transfer/execute
type ExecuteTransferResponse struct {
	TransactionID    string  `json:"transaction_id"`
	Status           string  `json:"status"`
	Amount           float64 `json:"amount"`
	PayeeName        string  `json:"payee_name"`
	RemainingBalance float64 `json:"remaining_balance"`
}

// HandleGetBalance handles GET /v1/skills/balance
func (s *Server) HandleGetBalance(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		userID = "default"
	}

	acc := s.mockData.GetBalance(userID)
	if acc == nil {
		http.Error(w, "Account not found", http.StatusNotFound)
		return
	}

	resp := BalanceResponse{
		AccountID:        "default",
		AvailableBalance: acc.Balance,
		Currency:         acc.Currency,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleGetLimits handles GET /v1/skills/limits
func (s *Server) HandleGetLimits(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		userID = "default"
	}

	lim := s.mockData.GetLimits(userID)
	if lim == nil {
		http.Error(w, "Limits not found", http.StatusNotFound)
		return
	}

	resp := LimitsResponse{
		DailyLimit: lim.DailyLimit,
		UsedToday:  lim.UsedToday,
		Remaining:  lim.DailyLimit - lim.UsedToday,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleListPayees handles GET /v1/skills/payee/list
func (s *Server) HandleListPayees(w http.ResponseWriter, r *http.Request) {
	payees := s.mockData.GetAllPayees()
	payeeInfos := make([]PayeeInfo, 0, len(payees))

	for _, p := range payees {
		payeeInfos = append(payeeInfos, PayeeInfo{
			PayeeID:       p.ID,
			Name:          p.Name,
			AccountNumber: "****" + p.Account[len(p.Account)-4:],
			BankName:      p.BankName,
		})
	}

	resp := ListPayeesResponse{
		Payees: payeeInfos,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleResolvePayee handles POST /v1/skills/payee/resolve
func (s *Server) HandleResolvePayee(w http.ResponseWriter, r *http.Request) {
	var req ResolvePayeeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	payee := s.mockData.ResolvePayee(req.Query)
	var resp ResolvePayeeResponse

	if payee != nil {
		resp = ResolvePayeeResponse{
			Resolved: true,
			Payee: &PayeeInfo{
				PayeeID:       payee.ID,
				Name:          payee.Name,
				AccountNumber: "****" + payee.Account[len(payee.Account)-4:],
				BankName:      payee.BankName,
			},
		}
	} else {
		resp = ResolvePayeeResponse{
			Resolved: false,
			Message:  "No payee found matching '" + req.Query + "'",
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleExecuteTransfer handles POST /v1/skills/transfer/execute
func (s *Server) HandleExecuteTransfer(w http.ResponseWriter, r *http.Request) {
	var req ExecuteTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	payee := s.mockData.GetPayeeByID(req.PayeeID)
	if payee == nil {
		http.Error(w, "Payee not found", http.StatusNotFound)
		return
	}

	txnID, remaining, err := s.mockData.ExecuteTransfer(req.UserID, req.PayeeID, req.Amount, req.IdempotencyKey)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	resp := ExecuteTransferResponse{
		TransactionID:    txnID,
		Status:           "completed",
		Amount:           req.Amount,
		PayeeName:        payee.Name,
		RemainingBalance: remaining,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
