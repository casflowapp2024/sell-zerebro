package websocket

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

type ticketEntry struct {
	orgID     int64
	userID    int64
	expiresAt time.Time
}

// TicketStore issues short-lived single-use tickets for WebSocket handshakes.
type TicketStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	entries map[string]ticketEntry
}

func NewTicketStore(ttl time.Duration) *TicketStore {
	if ttl <= 0 {
		ttl = 30 * time.Second
	}
	return &TicketStore{
		ttl:     ttl,
		entries: make(map[string]ticketEntry),
	}
}

func (s *TicketStore) Issue(orgID, userID int64) string {
	buf := make([]byte, 24)
	_, _ = rand.Read(buf)
	token := base64.RawURLEncoding.EncodeToString(buf)

	now := time.Now().UTC()
	s.mu.Lock()
	// Opportunistic prune of expired entries.
	for k, v := range s.entries {
		if now.After(v.expiresAt) {
			delete(s.entries, k)
		}
	}
	s.entries[token] = ticketEntry{
		orgID:     orgID,
		userID:    userID,
		expiresAt: now.Add(s.ttl),
	}
	s.mu.Unlock()
	return token
}

func (s *TicketStore) Consume(ticket string) (int64, int64, bool) {
	if ticket == "" {
		return 0, 0, false
	}
	now := time.Now().UTC()
	s.mu.Lock()
	entry, ok := s.entries[ticket]
	if ok {
		delete(s.entries, ticket)
	}
	s.mu.Unlock()

	if !ok || now.After(entry.expiresAt) {
		return 0, 0, false
	}
	return entry.orgID, entry.userID, true
}
