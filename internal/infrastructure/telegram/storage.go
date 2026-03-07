package telegram

import (
	"context"
	"sync"
)

type Storage interface {
	Get(ctx context.Context, userID int64) (string, error)
	Set(ctx context.Context, userID int64, state string) error
	Delete(ctx context.Context, userID int64) error
}

type MemoryStorage struct {
	mu     sync.RWMutex
	states map[int64]string
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{states: make(map[int64]string)}
}

func (s *MemoryStorage) Get(_ context.Context, userID int64) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.states[userID], nil
}

func (s *MemoryStorage) Set(_ context.Context, userID int64, state string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.states[userID] = state
	return nil
}

func (s *MemoryStorage) Delete(_ context.Context, userID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.states, userID)
	return nil
}
