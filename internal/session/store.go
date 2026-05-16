package session

import (
	"sync"
	"time"
)

type Session struct {
	ID         string    `json:"id"`
	RemoteAddr string    `json:"remote_addr"`
	StartedAt  time.Time `json:"started_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
	RxBytes    uint64    `json:"rx_bytes"`
	TxBytes    uint64    `json:"tx_bytes"`
}

type Store struct {
	mu      sync.RWMutex
	items   map[string]*Session
	maxIdle time.Duration
}

func NewStore(maxIdle time.Duration) *Store {
	return &Store{
		items:   make(map[string]*Session),
		maxIdle: maxIdle,
	}
}

func (s *Store) Upsert(id, remote string, rx, tx uint64) {
	now := time.Now().UTC()
	s.mu.Lock()
	defer s.mu.Unlock()

	if sess, ok := s.items[id]; ok {
		sess.LastSeenAt = now
		sess.RxBytes += rx
		sess.TxBytes += tx
		return
	}

	s.items[id] = &Session{
		ID:         id,
		RemoteAddr: remote,
		StartedAt:  now,
		LastSeenAt: now,
		RxBytes:    rx,
		TxBytes:    tx,
	}
}

func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, id)
}

func (s *Store) Snapshot() []Session {
	now := time.Now().UTC()
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]Session, 0, len(s.items))
	for id, sess := range s.items {
		if now.Sub(sess.LastSeenAt) > s.maxIdle {
			delete(s.items, id)
			continue
		}
		out = append(out, *sess)
	}
	return out
}
