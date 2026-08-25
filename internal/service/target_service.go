package service

import (
	"sort"
	"time"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/idgen"
)

func (s *Service) CreateTarget(input model.Target) (*model.Target, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetTargetByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateTarget(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetTarget(id string) (*model.Target, error) {
	return s.store.GetTarget(id)
}

func (s *Service) ListTargets(filter model.TargetFilter, page, size int) ([]*model.Target, int, error) {
	all := s.store.ListTargets()
	matched := make([]*model.Target, 0, len(all))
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
		return []*model.Target{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateTarget(id string, input model.Target) (*model.Target, error) {
	exist, err := s.store.GetTarget(id)
	if err != nil {
		return nil, err
	}
	exist.Name = input.Name
	exist.Type = input.Type
	exist.Endpoint = input.Endpoint
	exist.Region = input.Region
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateTarget(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteTarget(id string) error {
	return s.store.DeleteTarget(id)
}

func (s *Service) TransitionTarget(id, target string) (*model.Target, error) {
	if !model.TargetValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetTarget(id)
	if err != nil {
		return nil, err
	}
	if !model.TargetCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateTarget(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
