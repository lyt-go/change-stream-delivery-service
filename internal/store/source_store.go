package store

import (
	"changedatacapture/internal/model"
)

func (s *MemoryStore) CreateSource(x *model.Source) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.sources {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.sources[x.ID] = x
	return nil
}

func (s *MemoryStore) GetSource(id string) (*model.Source, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.sources[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetSourceByName(v string) (*model.Source, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.sources {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListSources() []*model.Source {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Source, 0, len(s.sources))
	for _, x := range s.sources {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateSource(x *model.Source) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sources[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.sources {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.sources[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteSource(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sources[id]; !ok {
		return ErrNotFound
	}
	delete(s.sources, id)
	return nil
}
