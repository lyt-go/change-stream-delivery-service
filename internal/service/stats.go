package service

import (
	"changedatacapture/internal/model"
)

// Overview 返回全局统计总览：每个实体的总数与按状态分布。
func (s *Service) Overview() map[string]interface{} {
	return map[string]interface{}{
		"sync-tasks":    s.countByStatus("SyncTask", s.store.ListSyncTasks()),
		"sources":       s.countByStatus("Source", s.store.ListSources()),
		"targets":       s.countByStatus("Target", s.store.ListTargets()),
		"change-events": s.countByStatus("ChangeEvent", s.store.ListChangeEvents()),
		"checkpoints":   s.countByStatus("Checkpoint", s.store.ListCheckpoints()),
		"validations":   s.countByStatus("Validation", s.store.ListValidations()),
	}
}

func (s *Service) countByStatus(kind string, list interface{}) map[string]interface{} {
	switch items := list.(type) {
	case []*model.SyncTask:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.Source:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.Target:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.ChangeEvent:
		return map[string]interface{}{"total": len(items)}
	case []*model.Checkpoint:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	case []*model.Validation:
		m := map[string]int{}
		for _, it := range items {
			m[it.Status]++
		}
		return map[string]interface{}{"total": len(items), "by_status": m}
	}
	return map[string]interface{}{"total": 0, "by_status": map[string]int{}}
}
