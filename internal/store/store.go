// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"changedatacapture/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateSyncTask(x *model.SyncTask) error
	GetSyncTask(id string) (*model.SyncTask, error)
	GetSyncTaskByName(v string) (*model.SyncTask, error)
	ListSyncTasks() []*model.SyncTask
	UpdateSyncTask(x *model.SyncTask) error
	DeleteSyncTask(id string) error
	CreateSource(x *model.Source) error
	GetSource(id string) (*model.Source, error)
	GetSourceByName(v string) (*model.Source, error)
	ListSources() []*model.Source
	UpdateSource(x *model.Source) error
	DeleteSource(id string) error
	CreateTarget(x *model.Target) error
	GetTarget(id string) (*model.Target, error)
	GetTargetByName(v string) (*model.Target, error)
	ListTargets() []*model.Target
	UpdateTarget(x *model.Target) error
	DeleteTarget(id string) error
	CreateChangeEvent(x *model.ChangeEvent) error
	GetChangeEvent(id string) (*model.ChangeEvent, error)
	ListChangeEvents() []*model.ChangeEvent
	DeleteChangeEvent(id string) error
	CreateCheckpoint(x *model.Checkpoint) error
	GetCheckpoint(id string) (*model.Checkpoint, error)
	GetCheckpointByTaskID(v string) (*model.Checkpoint, error)
	ListCheckpoints() []*model.Checkpoint
	UpdateCheckpoint(x *model.Checkpoint) error
	DeleteCheckpoint(id string) error
	CreateValidation(x *model.Validation) error
	GetValidation(id string) (*model.Validation, error)
	GetValidationByTaskID(v string) (*model.Validation, error)
	ListValidations() []*model.Validation
	UpdateValidation(x *model.Validation) error
	DeleteValidation(id string) error
}
