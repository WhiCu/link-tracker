package telegram

import "sync"

type DataStorage struct {
	mu   sync.RWMutex
	data map[int64]map[string]string
}

func NewDataStorage() *DataStorage {
	return &DataStorage{data: make(map[int64]map[string]string)}
}

func (s *DataStorage) Set(chatID int64, key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data[chatID] == nil {
		s.data[chatID] = make(map[string]string)
	}
	s.data[chatID][key] = value
}

func (s *DataStorage) Get(chatID int64, key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data[chatID][key]
}

func (s *DataStorage) Clear(chatID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, chatID)
}
