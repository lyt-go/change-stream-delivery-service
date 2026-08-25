package service

import (
	"sort"
	"time"

	"changedatacapture/internal/model"
	"changedatacapture/pkg/idgen"
)

func (s *Service) CreateChangeEvent(input model.ChangeEvent) (*model.ChangeEvent, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	input.ID = idgen.Hex()
	input.CreatedAt = now
	input.UpdatedAt = now
	if err := s.store.CreateChangeEvent(&input); err != nil {
		return nil, err
	}
	return &input, nil
}

func (s *Service) GetChangeEvent(id string) (*model.ChangeEvent, error) {
	return s.store.GetChangeEvent(id)
}

func (s *Service) ListChangeEvents(filter model.ChangeEventFilter, page, size int) ([]*model.ChangeEvent, int, error) {
	all := s.store.ListChangeEvents()
	matched := make([]*model.ChangeEvent, 0, len(all))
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
		return []*model.ChangeEvent{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteChangeEvent(id string) error {
	return s.store.DeleteChangeEvent(id)
}
