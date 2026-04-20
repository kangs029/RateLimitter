package store

import "sync"

type Stats struct {
	TotalRequests int `json:"total_requests"`
	AcceptedCount int `json:"accepted_count"`
	RejectedCount int `json:"rejected_count"`
}

type Store struct {
	mu    sync.RWMutex
	users map[string]*Stats
}

func New() *Store {
	return &Store{users: make(map[string]*Stats)}
}

func (s *Store) RecordAccepted(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.getOrCreate(userID)
	st.TotalRequests++
	st.AcceptedCount++
}

func (s *Store) RecordRejected(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	st := s.getOrCreate(userID)
	st.TotalRequests++
	st.RejectedCount++
}

func (s *Store) GetAll() map[string]Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]Stats, len(s.users))
	for k, v := range s.users {
		result[k] = *v
	}
	return result
}

func (s *Store) getOrCreate(userID string) *Stats {
	st, ok := s.users[userID]
	if !ok {
		st = &Stats{}
		s.users[userID] = st
	}
	return st
}
