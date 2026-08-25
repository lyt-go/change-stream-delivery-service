package store

import (
	"changedatacapture/internal/model"
)

func (s *MemoryStore) CreateValidation(x *model.Validation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.validations {
		if exist.TaskID == x.TaskID {
			return ErrConflict
		}
	}
	s.validations[x.ID] = x
	return nil
}

func (s *MemoryStore) GetValidation(id string) (*model.Validation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.validations[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetValidationByTaskID(v string) (*model.Validation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.validations {
		if x.TaskID == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListValidations() []*model.Validation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Validation, 0, len(s.validations))
	for _, x := range s.validations {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateValidation(x *model.Validation) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.validations[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.validations {
		if exist.ID != x.ID && exist.TaskID == x.TaskID {
			return ErrConflict
		}
	}
	s.validations[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteValidation(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.validations[id]; !ok {
		return ErrNotFound
	}
	delete(s.validations, id)
	return nil
}
