// Checkpoint 领域模型（断点续传位点）。
package model

import (
	"strings"
	"time"
)

const (
	CheckpointStatusPending   = "pending"
	CheckpointStatusCommitted = "committed"
)

type Checkpoint struct {
	ID        string    `json:"id"`
	TaskID    string    `json:"task_id"`
	Position  string    `json:"position"`
	Sequence  int64     `json:"sequence"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Checkpoint) Validate() error {
	x.TaskID = strings.TrimSpace(x.TaskID)
	if x.TaskID == "" {
		return NewValidationError("task_id", "任务ID不能为空")
	}
	x.Position = strings.TrimSpace(x.Position)
	if x.Position == "" {
		return NewValidationError("position", "位点不能为空")
	}
	if x.Sequence < 0 {
		return NewValidationError("sequence", "序号不能为负数")
	}
	if x.Status == "" {
		x.Status = CheckpointStatusPending
	}
	if !CheckpointValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func CheckpointValidStatus(s string) bool {
	switch s {
	case "pending", "committed":
		return true
	default:
		return false
	}
}

var checkpointTransitions = map[string]map[string]bool{
	CheckpointStatusPending:   {"committed": true},
	CheckpointStatusCommitted: {"pending": true},
}

func CheckpointCanTransition(from, to string) bool {
	if m, ok := checkpointTransitions[from]; ok {
		return m[to]
	}
	return false
}

type CheckpointFilter struct {
	Status string
	TaskId string
}

func (f CheckpointFilter) Match(x *Checkpoint) bool {
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	if f.TaskId != "" && x.TaskID != f.TaskId {
		return false
	}
	return true
}
