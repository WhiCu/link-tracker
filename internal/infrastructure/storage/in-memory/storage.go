package inmemory

import (
	"context"
	"log/slog"
	"net/url"
	"sync"
	"sync/atomic"
	"time"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/scrapper/service"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	srgerror "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/storage/error"
)

// Storage implementation of [service.Storage]
type Storage struct {
	mu    sync.RWMutex
	chats map[int64]map[string]domain.Link // chatID -> (url.String() -> Link)
	seq   atomic.Int64
	log   *slog.Logger
}

var _ service.Storage = (*Storage)(nil)

func NewStorage(log *slog.Logger) *Storage {
	return &Storage{
		chats: make(map[int64]map[string]domain.Link),
		log:   log,
	}
}

// AddChat implements [service.Storage]
func (s *Storage) AddChat(_ context.Context, chatID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.chats[chatID]; exists {
		return srgerror.ErrChatAlreadyExists
	}

	s.chats[chatID] = make(map[string]domain.Link)

	return nil
}

// RemoveChat implements [service.Storage]
func (s *Storage) RemoveChat(_ context.Context, chatID int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.chats[chatID]; !exists {
		return srgerror.ErrChatNotFound
	}

	delete(s.chats, chatID)

	return nil
}

// ChatExists implements [service.Storage]
func (s *Storage) ChatExists(_ context.Context, chatID int64) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.chats[chatID]

	return exists
}

// GetLinks implements [service.Storage]
func (s *Storage) GetLinks(_ context.Context, chatID int64) ([]domain.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	links, exists := s.chats[chatID]
	if !exists {
		return nil, srgerror.ErrChatNotFound
	}

	result := make([]domain.Link, 0, len(links))
	for _, l := range links {
		result = append(result, l)
	}

	return result, nil
}

// AddLink implements [service.Storage]
func (s *Storage) AddLink(_ context.Context, chatID int64, link domain.Link) (*domain.Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	links, exists := s.chats[chatID]
	if !exists {
		return nil, srgerror.ErrChatNotFound
	}

	key := link.URL.String()

	if _, exists := links[key]; exists {
		return nil, srgerror.ErrLinkAlreadyExists
	}

	link.ID = s.seq.Add(1)
	links[key] = link

	return &link, nil
}

// RemoveLink implements [service.Storage]
func (s *Storage) RemoveLink(_ context.Context, chatID int64, linkURL url.URL) (*domain.Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	links, exists := s.chats[chatID]
	if !exists {
		return nil, srgerror.ErrChatNotFound
	}

	key := linkURL.String()

	link, exists := links[key]
	if !exists {
		return nil, srgerror.ErrLinkNotFound
	}

	delete(links, key)

	return &link, nil
}

// GetAllChatLinks implements [service.Storage]
func (s *Storage) GetAllChatLinks(_ context.Context) (map[int64][]domain.Link, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make(map[int64][]domain.Link, len(s.chats))
	for chatID, links := range s.chats {
		chatLinks := make([]domain.Link, 0, len(links))
		for _, l := range links {
			chatLinks = append(chatLinks, l)
		}
		result[chatID] = chatLinks
	}

	return result, nil
}

// UpdateLinkLastChecked implements [service.Storage]
func (s *Storage) UpdateLinkLastChecked(_ context.Context, chatID int64, linkURL url.URL, at time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	links, exists := s.chats[chatID]
	if !exists {
		return srgerror.ErrChatNotFound
	}

	key := linkURL.String()

	link, exists := links[key]
	if !exists {
		return srgerror.ErrLinkNotFound
	}

	link.LastCheckedAt = at
	links[key] = link

	return nil
}
