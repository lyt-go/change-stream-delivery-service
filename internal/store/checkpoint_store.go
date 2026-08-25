package store

import (
	"changedatacapture/internal/model"
)

func (s *MemoryStore) CreateCheckpoint(x *model.Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.checkpoints {
		if exist.TaskID == x.TaskID {
			return ErrConflict
		}
	}
	s.checkpoints[x.ID] = x
	return nil
}

func (s *MemoryStore) GetCheckpoint(id string) (*model.Checkpoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.checkpoints[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetCheckpointByTaskID(v string) (*model.Checkpoint, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.checkpoints {
		if x.TaskID == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListCheckpoints() []*model.Checkpoint {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Checkpoint, 0, len(s.checkpoints))
	for _, x := range s.checkpoints {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateCheckpoint(x *model.Checkpoint) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.checkpoints[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.checkpoints {
		if exist.ID != x.ID && exist.TaskID == x.TaskID {
			return ErrConflict
		}
	}
	s.checkpoints[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteCheckpoint(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.checkpoints[id]; !ok {
		return ErrNotFound
	}
	delete(s.checkpoints, id)
	return nil
}
