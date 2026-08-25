package store

import (
	"sync"

	"changedatacapture/internal/model"
)

type MemoryStore struct {
	mu           sync.RWMutex
	syncTasks    map[string]*model.SyncTask
	sources      map[string]*model.Source
	targets      map[string]*model.Target
	changeEvents map[string]*model.ChangeEvent
	checkpoints  map[string]*model.Checkpoint
	validations  map[string]*model.Validation
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		syncTasks:    make(map[string]*model.SyncTask),
		sources:      make(map[string]*model.Source),
		targets:      make(map[string]*model.Target),
		changeEvents: make(map[string]*model.ChangeEvent),
		checkpoints:  make(map[string]*model.Checkpoint),
		validations:  make(map[string]*model.Validation),
	}
}

var _ Store = (*MemoryStore)(nil)
