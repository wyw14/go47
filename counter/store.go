package counter

import (
	"sync"
	"example.com/go47/sample"
)

type Store struct {
	mu sync.RWMutex
	items map[string]sample.LogEvent
}

func New() *Store { return &Store{items: make(map[string]sample.LogEvent)} }

func (s *Store) Save(e sample.LogEvent) {
	s.mu.Lock(); defer s.mu.Unlock()
	s.items[e.ID] = e.Clone()
}

func (s *Store) Get(id string) (sample.LogEvent, bool) {
	s.mu.RLock(); defer s.mu.RUnlock()
	e, ok := s.items[id]
	return e.Clone(), ok
}
