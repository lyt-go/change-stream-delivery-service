// Target 领域模型（目标数据源）。
package model

import (
	"strings"
	"time"
)

const (
	TargetStatusConnected    = "connected"
	TargetStatusDisconnected = "disconnected"
	TargetTypeElasticsearch  = "elasticsearch"
	TargetTypeBigquery       = "bigquery"
	TargetTypeRedis          = "redis"
	TargetTypeS3             = "s3"
)

type Target struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Endpoint  string    `json:"endpoint"`
	Region    string    `json:"region"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Target) Validate() error {
	x.Name = strings.TrimSpace(x.Name)
	if x.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	x.Type = strings.TrimSpace(x.Type)
	if x.Type == "" {
		return NewValidationError("type", "类型不能为空")
	}
	if x.Type != "" {
		switch x.Type {
		case "elasticsearch", "bigquery", "redis", "s3":
		default:
			return NewValidationError("type", "类型不合法")
		}
	}
	x.Endpoint = strings.TrimSpace(x.Endpoint)
	if x.Endpoint == "" {
		return NewValidationError("endpoint", "目标端点不能为空")
	}
	x.Region = strings.TrimSpace(x.Region)
	if x.Status == "" {
		x.Status = TargetStatusConnected
	}
	if !TargetValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func TargetValidStatus(s string) bool {
	switch s {
	case "connected", "disconnected":
		return true
	default:
		return false
	}
}

var targetTransitions = map[string]map[string]bool{
	TargetStatusConnected:    {"disconnected": true},
	TargetStatusDisconnected: {"connected": true},
}

func TargetCanTransition(from, to string) bool {
	if m, ok := targetTransitions[from]; ok {
		return m[to]
	}
	return false
}

type TargetFilter struct {
	Type   string
	Status string
}

func (f TargetFilter) Match(x *Target) bool {
	if f.Type != "" && x.Type != f.Type {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}
