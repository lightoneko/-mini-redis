package store

import "sync"

type SingleMapStore struct {
	mu   sync.RWMutex
	data map[string][]byte
}

func NewSingleMapStore() *SingleMapStore {
	return &SingleMapStore{
		data: make(map[string][]byte, 1),
	}
}

func (s *SingleMapStore) Set(key string, value []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = cloneByte(value)
}

func (s *SingleMapStore) Get(key string) ([]byte, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.data[key]

	if !ok {
		return nil, false
	}

	return cloneByte(item), true
}

func (s *SingleMapStore) Del(keys []string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	var count int64 = 0

	for _, elem := range keys {
		_, ok := s.data[elem]
		if !ok {
			continue
		}

		count++
		delete(s.data, elem)
	}

	return count
}

func (s *SingleMapStore) Exists(keys []string) int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var count int64 = 0

	for _, elem := range keys {
		_, ok := s.data[elem]
		if !ok {
			continue
		}

		count++
	}

	return count
}

func cloneByte(b []byte) []byte {
	cloneB := make([]byte, len(b))
	copy(cloneB, b)
	return cloneB
}
