package service

import (
	"sort"
	"time"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/idgen"
)

func (s *Service) CreateSyncTask(input model.SyncTask) (*model.SyncTask, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetSyncTaskByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateSyncTask(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetSyncTask(id string) (*model.SyncTask, error) {
	return s.store.GetSyncTask(id)
}

func (s *Service) ListSyncTasks(filter model.SyncTaskFilter, page, size int) ([]*model.SyncTask, int, error) {
	all := s.store.ListSyncTasks()
	matched := make([]*model.SyncTask, 0, len(all))
	for _, x := range all {
		if filter.Match(x) {
			matched = append(matched, x)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.SyncTask{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateSyncTask(id string, input model.SyncTask) (*model.SyncTask, error) {
	exist, err := s.store.GetSyncTask(id)
	if err != nil {
		return nil, err
	}
	exist.Name = input.Name
	exist.SourceID = input.SourceID
	exist.TargetID = input.TargetID
	exist.Schedule = input.Schedule
	exist.TableFilter = input.TableFilter
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateSyncTask(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteSyncTask(id string) error {
	return s.store.DeleteSyncTask(id)
}

func (s *Service) TransitionSyncTask(id, target string) (*model.SyncTask, error) {
	if !model.SyncTaskValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetSyncTask(id)
	if err != nil {
		return nil, err
	}
	if !model.SyncTaskCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateSyncTask(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
