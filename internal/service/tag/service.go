package tag

import (
	"context"
	"errors"

	"bookmark-api/internal/model"
	tagrepo "bookmark-api/internal/repository/tag"
	"bookmark-api/pkg/apperror"
)

type Service struct {
	tags *tagrepo.Repository
}

func New(tags *tagrepo.Repository) *Service {
	return &Service{tags: tags}
}

func (s *Service) List(ctx context.Context) ([]model.Tag, error) {
	tags, err := s.tags.List(ctx)
	if err != nil {
		return nil, apperror.Internal("list tags", err)
	}
	return tags, nil
}

func (s *Service) Create(ctx context.Context, name string) (model.Tag, error) {
	if name == "" {
		return model.Tag{}, apperror.BadRequest("tag name is required")
	}
	tag, err := s.tags.Create(ctx, name)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return model.Tag{}, appErr
		}
		return model.Tag{}, apperror.Internal("create tag", err)
	}
	return tag, nil
}

func (s *Service) FindByName(ctx context.Context, name string) (model.Tag, error) {
	tag, err := s.tags.FindByName(ctx, name)
	if err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {
			return model.Tag{}, err
		}
		return model.Tag{}, apperror.Internal("find tag by name", err)
	}
	return tag, nil
}
