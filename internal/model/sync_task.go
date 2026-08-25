// SyncTask 领域模型（同步任务）。
package model

import (
	"strings"
	"time"
)

const (
	SyncTaskStatusPending   = "pending"
	SyncTaskStatusRunning   = "running"
	SyncTaskStatusPaused    = "paused"
	SyncTaskStatusCompleted = "completed"
)

type SyncTask struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	SourceID    string    `json:"source_id"`
	TargetID    string    `json:"target_id"`
	Schedule    string    `json:"schedule"`
	TableFilter string    `json:"table_filter"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (x *SyncTask) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "任务名不能为空")
	}
	x.SourceID = strings.TrimSpace(x.SourceID)
	if x.SourceID == "" {
		return NewValidationError("source_id", "源ID不能为空")
	}
	x.TargetID = strings.TrimSpace(x.TargetID)
	if x.TargetID == "" {
		return NewValidationError("target_id", "目标ID不能为空")
	}
	x.Schedule = strings.TrimSpace(x.Schedule)
	x.TableFilter = strings.TrimSpace(x.TableFilter)
	if x.Status == "" {
		x.Status = SyncTaskStatusPending
	}
	if !SyncTaskValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func SyncTaskValidStatus(s string) bool {
	switch s {
	case "pending", "running", "paused", "completed":
		return true
	default:
		return false
	}
}

var sync_taskTransitions = map[string]map[string]bool{
	SyncTaskStatusPending:   {"running": true},
	SyncTaskStatusRunning:   {"paused": true, "completed": true},
	SyncTaskStatusPaused:    {"running": true},
	SyncTaskStatusCompleted: {"pending": true},
}

func SyncTaskCanTransition(from, to string) bool {
	if m, ok := sync_taskTransitions[from]; ok {
		return m[to]
	}
	return false
}

type SyncTaskFilter struct {
	Status string
}

func (f SyncTaskFilter) Match(x *SyncTask) bool {
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}
