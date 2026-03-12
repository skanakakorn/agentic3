package main

import (
	"fmt"
	"time"

	"go.temporal.io/sdk/workflow"
)

// TransferInput is the input for TransferWorkflow
type TransferInput struct {
	UserID         string  `json:"user_id"`
	Amount         float64 `json:"amount"`
	PayeeID        string  `json:"payee_id"`
	IdempotencyKey string  `json:"idempotency_key"`
}

// TransferOutput is the output of TransferWorkflow
type TransferOutput struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Message       string `json:"message"`
}

// BalanceResult is the result of CheckBalanceActivity
type BalanceResult struct {
	Available float64
	Currency  string
}

// LimitsResult is the result of CheckLimitsActivity
type LimitsResult struct {
	WouldExceed bool
	Remaining   float64
}

// TransferResult is the result of ExecuteTransferActivity
type TransferResult struct {
	TransactionID    string
	PayeeName        string
	RemainingBalance float64
}

// TransferWorkflow orchestrates a money transfer
func TransferWorkflow(ctx workflow.Context, input TransferInput) (*TransferOutput, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var activities *Activities // nil pointer is fine for method reference

	// Step 1: Check balance
	var balance BalanceResult
	err := workflow.ExecuteActivity(ctx, activities.CheckBalanceActivity, input.UserID).Get(ctx, &balance)
	if err != nil {
		return &TransferOutput{Success: false, Message: "Failed to check balance: " + err.Error()}, nil
	}
	if balance.Available < input.Amount {
		return &TransferOutput{Success: false, Message: "Insufficient funds"}, nil
	}

	// Step 2: Check limits
	var limits LimitsResult
	err = workflow.ExecuteActivity(ctx, activities.CheckLimitsActivity, input.UserID, input.Amount).Get(ctx, &limits)
	if err != nil {
		return &TransferOutput{Success: false, Message: "Failed to check limits: " + err.Error()}, nil
	}
	if limits.WouldExceed {
		return &TransferOutput{Success: false, Message: "Exceeds daily limit"}, nil
	}

	// Step 3: Execute transfer
	var result TransferResult
	err = workflow.ExecuteActivity(ctx, activities.ExecuteTransferActivity, ExecuteActivityInput{
		UserID:         input.UserID,
		PayeeID:        input.PayeeID,
		Amount:         input.Amount,
		IdempotencyKey: input.IdempotencyKey,
	}).Get(ctx, &result)

	if err != nil {
		return &TransferOutput{Success: false, Message: "Transfer failed: " + err.Error()}, nil
	}

	return &TransferOutput{
		Success:       true,
		TransactionID: result.TransactionID,
		Message:       fmt.Sprintf("Successfully transferred ฿%.2f to %s", input.Amount, result.PayeeName),
	}, nil
}
