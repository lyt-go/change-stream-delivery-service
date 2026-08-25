package service

import (
	"sort"
	"time"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/idgen"
)

func (s *Service) CreateSource(input model.Source) (*model.Source, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetSourceByName(input.Name); err == nil {
		return nil, model.NewValidationError("name", "已存在")
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateSource(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetSource(id string) (*model.Source, error) {
	return s.store.GetSource(id)
}

func (s *Service) ListSources(filter model.SourceFilter, page, size int) ([]*model.Source, int, error) {
	all := s.store.ListSources()
	matched := make([]*model.Source, 0, len(all))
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
		return []*model.Source{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateSource(id string, input model.Source) (*model.Source, error) {
	exist, err := s.store.GetSource(id)
	if err != nil {
		return nil, err
	}
	exist.Name = input.Name
	exist.Type = input.Type
	exist.Host = input.Host
	exist.Port = input.Port
	exist.Database = input.Database
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateSource(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

func (s *Service) DeleteSource(id string) error {
	return s.store.DeleteSource(id)
}

func (s *Service) TransitionSource(id, target string) (*model.Source, error) {
	if !model.SourceValidStatus(target) {
		return nil, model.NewValidationError("status", "目标状态不合法")
	}
	exist, err := s.store.GetSource(id)
	if err != nil {
		return nil, err
	}
	if !model.SourceCanTransition(exist.Status, target) {
		return nil, model.NewValidationError("status", "不允许从 "+exist.Status+" 流转到 "+target)
	}
	exist.Status = target
	exist.UpdatedAt = time.Now()
	if err := s.store.UpdateSource(exist); err != nil {
		return nil, err
	}
	return exist, nil
}
