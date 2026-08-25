// Source 领域模型（源数据源）。
package model

import (
	"strings"
	"time"
)

const (
	SourceStatusConnected    = "connected"
	SourceStatusDisconnected = "disconnected"
	SourceTypeMysql          = "mysql"
	SourceTypeKafka          = "kafka"
	SourceTypeFile           = "file"
	SourceTypePostgres       = "postgres"
)

type Source struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Host      string    `json:"host"`
	Port      int       `json:"port"`
	Database  string    `json:"database"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (x *Source) Validate() error {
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
		case "mysql", "kafka", "file", "postgres":
		default:
			return NewValidationError("type", "类型不合法")
		}
	}
	x.Host = strings.TrimSpace(x.Host)
	if x.Host == "" {
		return NewValidationError("host", "主机不能为空")
	}
	if x.Port <= 0 {
		return NewValidationError("port", "端口必须为正数")
	}
	x.Database = strings.TrimSpace(x.Database)
	if x.Status == "" {
		x.Status = SourceStatusConnected
	}
	if !SourceValidStatus(x.Status) {
		return NewValidationError("status", "状态不合法")
	}
	return nil
}

func SourceValidStatus(s string) bool {
	switch s {
	case "connected", "disconnected":
		return true
	default:
		return false
	}
}

var sourceTransitions = map[string]map[string]bool{
	SourceStatusConnected:    {"disconnected": true},
	SourceStatusDisconnected: {"connected": true},
}

func SourceCanTransition(from, to string) bool {
	if m, ok := sourceTransitions[from]; ok {
		return m[to]
	}
	return false
}

type SourceFilter struct {
	Type   string
	Status string
}

func (f SourceFilter) Match(x *Source) bool {
	if f.Type != "" && x.Type != f.Type {
		return false
	}
	if f.Status != "" && x.Status != f.Status {
		return false
	}
	return true
}
