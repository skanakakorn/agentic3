package main

import (
	"context"
)

// ExecuteActivityInput is the input for ExecuteTransferActivity
type ExecuteActivityInput struct {
	UserID         string
	PayeeID        string
	Amount         float64
	IdempotencyKey string
}

// Activities holds the activity implementations
type Activities struct {
	mockData *MockData
}

// NewActivities creates a new Activities instance
func NewActivities(mockData *MockData) *Activities {
	return &Activities{mockData: mockData}
}

// CheckBalanceActivity checks the account balance
func (a *Activities) CheckBalanceActivity(ctx context.Context, userID string) (*BalanceResult, error) {
	acc := a.mockData.GetBalance(userID)
	if acc == nil {
		return &BalanceResult{Available: 0, Currency: "THB"}, nil
	}
	return &BalanceResult{
		Available: acc.Balance,
		Currency:  acc.Currency,
	}, nil
}

// CheckLimitsActivity checks if the transfer would exceed limits
func (a *Activities) CheckLimitsActivity(ctx context.Context, userID string, amount float64) (*LimitsResult, error) {
	lim := a.mockData.GetLimits(userID)
	if lim == nil {
		return &LimitsResult{WouldExceed: false, Remaining: 50000}, nil
	}
	remaining := lim.DailyLimit - lim.UsedToday
	return &LimitsResult{
		WouldExceed: amount > remaining,
		Remaining:   remaining,
	}, nil
}

// ExecuteTransferActivity executes the actual transfer
func (a *Activities) ExecuteTransferActivity(ctx context.Context, input ExecuteActivityInput) (*TransferResult, error) {
	payee := a.mockData.GetPayeeByID(input.PayeeID)
	payeeName := "Unknown"
	if payee != nil {
		payeeName = payee.Name
	}

	txnID, remaining, err := a.mockData.ExecuteTransfer(
		input.UserID,
		input.PayeeID,
		input.Amount,
		input.IdempotencyKey,
	)
	if err != nil {
		return nil, err
	}

	return &TransferResult{
		TransactionID:    txnID,
		PayeeName:        payeeName,
		RemainingBalance: remaining,
	}, nil
}

