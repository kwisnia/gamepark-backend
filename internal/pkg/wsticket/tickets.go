package wsticket

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

const DefaultTTL = 30 * time.Second

type wsTicket struct {
	UserID    uint
	UserName  string
	ExpiresAt time.Time
}

// Store issues and atomically consumes short-lived one-time WebSocket auth tickets.
type Store struct {
	mu      sync.Mutex
	tickets map[string]wsTicket
	ttl     time.Duration
}

// NewStore creates a ticket store with the given TTL.
func NewStore(ttl time.Duration) *Store {
	return &Store{
		tickets: make(map[string]wsTicket),
		ttl:     ttl,
	}
}

var defaultStore = NewStore(DefaultTTL)

// Issue generates and stores a one-time ticket for the authenticated user.
func (s *Store) Issue(userID uint, userName string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	for k, t := range s.tickets {
		if !now.Before(t.ExpiresAt) {
			delete(s.tickets, k)
		}
	}
	s.tickets[token] = wsTicket{
		UserID:    userID,
		UserName:  userName,
		ExpiresAt: now.Add(s.ttl),
	}
	return token, nil
}

// Consume atomically validates and deletes a one-time ticket.
func (s *Store) Consume(token string) (uint, string, bool) {
	if token == "" {
		return 0, "", false
	}
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tickets[token]
	if !ok {
		return 0, "", false
	}
	delete(s.tickets, token)
	if !now.Before(t.ExpiresAt) {
		return 0, "", false
	}
	return t.UserID, t.UserName, true
}

// IssueTicket issues a short-lived ticket from the default store.
func IssueTicket(userID uint, userName string) (string, error) {
	return defaultStore.Issue(userID, userName)
}

// ConsumeTicket consumes a ticket from the default store.
func ConsumeTicket(token string) (uint, string, bool) {
	return defaultStore.Consume(token)
}
