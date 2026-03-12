package main

import (
	"fmt"
	"strings"
	"sync"
)

// Account represents a bank account
type Account struct {
	Balance  float64
	Currency string
}

// Payee represents a saved payee
type Payee struct {
	ID       string
	Name     string
	Nickname string
	Account  string
	BankName string
}

// Limit represents transfer limits
type Limit struct {
	DailyLimit float64
	UsedToday  float64
}

// MockData holds all in-memory mock data
type MockData struct {
	mu            sync.RWMutex
	accounts      map[string]*Account
	payees        map[string]*Payee
	limits        map[string]*Limit
	processedTxns map[string]string // idempotency_key -> transaction_id
	nextTxnID     int
}

// NewMockData creates and initializes mock data
func NewMockData() *MockData {
	return &MockData{
		accounts: map[string]*Account{
			"default": {Balance: 5000.00, Currency: "THB"},
		},
		payees: map[string]*Payee{
			"P001": {ID: "P001", Name: "Mom", Nickname: "mom", Account: "1234567890", BankName: "Bangkok Bank"},
			"P002": {ID: "P002", Name: "Dad", Nickname: "dad", Account: "0987654321", BankName: "Kasikorn Bank"},
			"P003": {ID: "P003", Name: "John Smith", Nickname: "john", Account: "5555555555", BankName: "SCB"},
		},
		limits: map[string]*Limit{
			"default": {DailyLimit: 50000.00, UsedToday: 0.00},
		},
		processedTxns: make(map[string]string),
		nextTxnID:     1000,
	}
}

// GetBalance returns the balance for a user
func (m *MockData) GetBalance(userID string) *Account {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if acc, ok := m.accounts["default"]; ok {
		return acc
	}
	return nil
}

// GetLimits returns the limits for a user
func (m *MockData) GetLimits(userID string) *Limit {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if lim, ok := m.limits["default"]; ok {
		return &Limit{
			DailyLimit: lim.DailyLimit,
			UsedToday:  lim.UsedToday,
		}
	}
	return nil
}

// ResolvePayee looks up a payee by name or nickname
func (m *MockData) ResolvePayee(query string) *Payee {
	m.mu.RLock()
	defer m.mu.RUnlock()
	query = strings.ToLower(strings.TrimSpace(query))

	// First try exact match
	for _, p := range m.payees {
		if strings.ToLower(p.Nickname) == query || strings.ToLower(p.Name) == query {
			return p
		}
	}

	// Then try partial match (contains)
	for _, p := range m.payees {
		nameLower := strings.ToLower(p.Name)
		nicknameLower := strings.ToLower(p.Nickname)
		if strings.Contains(nameLower, query) || strings.Contains(query, nameLower) ||
			(nicknameLower != "" && (strings.Contains(nicknameLower, query) || strings.Contains(query, nicknameLower))) {
			return p
		}
	}

	return nil
}

// GetPayeeByID returns a payee by ID
func (m *MockData) GetPayeeByID(payeeID string) *Payee {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.payees[payeeID]
}

// GetAllPayees returns all payees
func (m *MockData) GetAllPayees() []*Payee {
	m.mu.RLock()
	defer m.mu.RUnlock()
	payees := make([]*Payee, 0, len(m.payees))
	for _, p := range m.payees {
		payees = append(payees, p)
	}
	return payees
}

// ExecuteTransfer performs a transfer with idempotency
func (m *MockData) ExecuteTransfer(userID, payeeID string, amount float64, idempotencyKey string) (string, float64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check idempotency
	if txnID, ok := m.processedTxns[idempotencyKey]; ok {
		acc := m.accounts["default"]
		return txnID, acc.Balance, nil
	}

	// Perform transfer
	acc := m.accounts["default"]
	acc.Balance -= amount

	// Update daily limit usage
	lim := m.limits["default"]
	lim.UsedToday += amount

	// Generate transaction ID
	m.nextTxnID++
	txnID := fmt.Sprintf("TXN%d", m.nextTxnID)
	m.processedTxns[idempotencyKey] = txnID

	return txnID, acc.Balance, nil
}
