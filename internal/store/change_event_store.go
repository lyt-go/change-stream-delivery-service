package store

import (
	"changedatacapture/internal/model"
)

func (s *MemoryStore) CreateChangeEvent(x *model.ChangeEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.changeEvents[x.ID] = x
	return nil
}

func (s *MemoryStore) GetChangeEvent(id string) (*model.ChangeEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.changeEvents[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) ListChangeEvents() []*model.ChangeEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ChangeEvent, 0, len(s.changeEvents))
	for _, x := range s.changeEvents {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) DeleteChangeEvent(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.changeEvents[id]; !ok {
		return ErrNotFound
	}
	delete(s.changeEvents, id)
	return nil
}
