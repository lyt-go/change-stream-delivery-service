package service

import (
	"sort"
	"time"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/idgen"
)

func (s *Service) CreateValidation(input model.Validation) (*model.Validation, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetValidationByTaskID(input.TaskID); err == nil {
		return nil, model.NewValidationError("task_id", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateValidation(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetValidation(id string) (*model.Validation, error) {
	return s.store.GetValidation(id)
}

func (s *Service) ListValidations(filter model.ValidationFilter, page, size int) ([]*model.Validation, int, error) {
	all := s.store.ListValidations()
	matched := make([]*model.Validation, 0, len(all))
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
		return []*model.Validation{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateValidation(id string, input model.Validation) (*model.Validation, error) {
	exist, err := s.store.GetValidation(id)
	if err != nil {
		return nil, err
	}
	exist.TaskID = input.TaskID
	exist.Type = input.Type
	exist.Threshold = input.Threshold
	exist.Expected = input.Expected
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateValidation(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteValidation(id string) error {
	return s.store.DeleteValidation(id)
}

func (s *Service) TransitionValidation(id, target string) (*model.Validation, error) {
	if !model.ValidationValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetValidation(id)
	if err != nil {
		return nil, err
	}
	if !model.ValidationCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateValidation(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
