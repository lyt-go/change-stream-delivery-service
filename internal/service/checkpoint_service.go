package service

import (
	"sort"
	"time"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/idgen"
)

func (s *Service) CreateCheckpoint(input model.Checkpoint) (*model.Checkpoint, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetCheckpointByTaskID(input.TaskID); err == nil {
		return nil, model.NewValidationError("task_id", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateCheckpoint(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetCheckpoint(id string) (*model.Checkpoint, error) {
	return s.store.GetCheckpoint(id)
}

func (s *Service) ListCheckpoints(filter model.CheckpointFilter, page, size int) ([]*model.Checkpoint, int, error) {
	all := s.store.ListCheckpoints()
	matched := make([]*model.Checkpoint, 0, len(all))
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
		return []*model.Checkpoint{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateCheckpoint(id string, input model.Checkpoint) (*model.Checkpoint, error) {
	exist, err := s.store.GetCheckpoint(id)
	if err != nil {
		return nil, err
	}
	exist.TaskID = input.TaskID
	exist.Position = input.Position
	exist.Sequence = input.Sequence
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateCheckpoint(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteCheckpoint(id string) error {
	return s.store.DeleteCheckpoint(id)
}

func (s *Service) TransitionCheckpoint(id, target string) (*model.Checkpoint, error) {
	if !model.CheckpointValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetCheckpoint(id)
	if err != nil {
		return nil, err
	}
	if !model.CheckpointCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateCheckpoint(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
