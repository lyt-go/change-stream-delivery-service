package store

import (
	"changedatacapture/internal/model"
)

func (s *MemoryStore) CreateTarget(x *model.Target) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.targets {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.targets[x.ID] = x
	return nil
}

func (s *MemoryStore) GetTarget(id string) (*model.Target, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.targets[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetTargetByName(v string) (*model.Target, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.targets {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListTargets() []*model.Target {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Target, 0, len(s.targets))
	for _, x := range s.targets {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateTarget(x *model.Target) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.targets[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.targets {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.targets[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteTarget(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.targets[id]; !ok {
		return ErrNotFound
	}
	delete(s.targets, id)
	return nil
}
