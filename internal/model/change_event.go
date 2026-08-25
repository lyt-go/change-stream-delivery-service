// ChangeEvent 领域模型（变更事件）。
package model

import (
	"strings"
	"time"
)

const (
	ChangeEventOperationInsert = "insert"
	ChangeEventOperationUpdate = "update"
	ChangeEventOperationDelete = "delete"
)

type ChangeEvent struct {
	ID        string    `json:"id"`
	TaskID    string    `json:"task_id"`
	Table     string    `json:"table"`
	Operation string    `json:"operation"`
	Payload   string    `json:"payload"`
	Timestamp int64     `json:"timestamp"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *ChangeEvent) Validate() error {
	x.TaskID = strings.TrimSpace(x.TaskID)
	if x.TaskID == "" {
		return NewValidationError("task_id", "任务ID不能为空")
	}
	x.Table = strings.TrimSpace(x.Table)
	if x.Table == "" {
		return NewValidationError("table", "表名不能为空")
	}
	x.Operation = strings.TrimSpace(x.Operation)
	if x.Operation == "" {
		return NewValidationError("operation", "操作不能为空")
	}
	if x.Operation != "" {
		switch x.Operation {
		case "insert", "update", "delete":
		default:
			return NewValidationError("operation", "操作不合法")
		}
	}
	x.Payload = strings.TrimSpace(x.Payload)
	if x.Timestamp <= 0 {
		return NewValidationError("timestamp", "时间戳必须为正数")
	}
	return nil
}

type ChangeEventFilter struct {
	TaskId    string
	Table     string
	Operation string
}

func (f ChangeEventFilter) Match(x *ChangeEvent) bool {
	if f.TaskId != "" && x.TaskID != f.TaskId {
		return false
	}
	if f.Table != "" && x.Table != f.Table {
		return false
	}
	if f.Operation != "" && x.Operation != f.Operation {
		return false
	}
	return true
}
