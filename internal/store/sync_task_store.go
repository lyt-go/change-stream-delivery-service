package store

import (
	"changedatacapture/internal/model"
)

func (s *MemoryStore) CreateSyncTask(x *model.SyncTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.syncTasks {
		if exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.syncTasks[x.ID] = x
	return nil
}

func (s *MemoryStore) GetSyncTask(id string) (*model.SyncTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	x, ok := s.syncTasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return x, nil
}

func (s *MemoryStore) GetSyncTaskByName(v string) (*model.SyncTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, x := range s.syncTasks {
		if x.Name == v {
			return x, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListSyncTasks() []*model.SyncTask {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.SyncTask, 0, len(s.syncTasks))
	for _, x := range s.syncTasks {
		list = append(list, x)
	}
	return list
}

func (s *MemoryStore) UpdateSyncTask(x *model.SyncTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.syncTasks[x.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.syncTasks {
		if exist.ID != x.ID && exist.Name == x.Name {
			return ErrConflict
		}
	}
	s.syncTasks[x.ID] = x
	return nil
}

func (s *MemoryStore) DeleteSyncTask(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.syncTasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.syncTasks, id)
	return nil
}
