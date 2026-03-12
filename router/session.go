package main

import (
	"sync"
)

// Session represents a conversation session
type Session struct {
	ConversationID string
	UserID         string
	Intent         string
	CollectedSlots map[string]interface{}
	WaitingAgent   string // "transfer" if waiting for cold path response
	Status         string // "idle", "collecting", "executing"
}

// SessionManager manages in-memory sessions
type SessionManager struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

// NewSessionManager creates a new session manager
func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions: make(map[string]*Session),
	}
}

// GetOrCreate gets an existing session or creates a new one
func (sm *SessionManager) GetOrCreate(conversationID, userID string) *Session {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if session, ok := sm.sessions[conversationID]; ok {
		return session
	}

	session := &Session{
		ConversationID: conversationID,
		UserID:         userID,
		CollectedSlots: make(map[string]interface{}),
		Status:         "idle",
	}
	sm.sessions[conversationID] = session
	return session
}

// Update updates a session
func (sm *SessionManager) Update(session *Session) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.sessions[session.ConversationID] = session
}

// Clear clears a session
func (sm *SessionManager) Clear(conversationID string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	delete(sm.sessions, conversationID)
}

