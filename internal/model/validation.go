// Validation 领域模型（数据校验规则）。
package model

import (
	"strings"
	"time"
)

const (
	ValidationStatusPassed = "passed"
	ValidationStatusFailed = "failed"
	ValidationTypeCount    = "count"
	ValidationTypeChecksum = "checksum"
	ValidationTypeRowCount = "row-count"
)

type Validation struct {
	ID        string    `json:"id"`
	TaskID    string    `json:"task_id"`
	Type      string    `json:"type"`
	Threshold int       `json:"threshold"`
	Expected  int64     `json:"expected"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Validation) Validate() error {
	x.TaskID = strings.TrimSpace(x.TaskID)
	if x.TaskID == "" {
		return NewValidationError("task_id", "任务ID不能为空")
	}
	x.Type = strings.TrimSpace(x.Type)
	if x.Type == "" {
		return NewValidationError("type", "校验类型不能为空")
	}
	if x.Type != "" {
		switch x.Type {
		case "count", "checksum", "row-count":
		default:
			return NewValidationError("type", "校验类型不合法")
		}
	}
	if x.Threshold <= 0 {
		return NewValidationError("threshold", "阈值必须为正数")
	}
	if x.Expected < 0 {
		return NewValidationError("expected", "期望值不能为负数")
	}
	if x.Status == "" {
		x.Status = ValidationStatusPassed
	}
	if !ValidationValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func ValidationValidStatus(s string) bool {
	switch s {
	case "passed", "failed":
		return true
	default:
		return false
	}
}

var validationTransitions = map[string]map[string]bool{
	ValidationStatusPassed: {"failed": true},
	ValidationStatusFailed: {"passed": true},
}

func ValidationCanTransition(from, to string) bool {
	if m, ok := validationTransitions[from]; ok {
		return m[to]
	}
	return false
}

type ValidationFilter struct {
	Type   string
	Status string
}

func (f ValidationFilter) Match(x *Validation) bool {
	if f.Type != "" && x.Type != f.Type {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}
