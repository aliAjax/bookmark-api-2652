package search

import (
	"context"
	"strings"
	"unicode/utf8"

	"bookmark-api/internal/model"
	searchrepo "bookmark-api/internal/repository/search"
	"bookmark-api/pkg/apperror"
)

const maxKeywordLength = 100

type Service struct {
	search *searchrepo.Repository
}

func New(search *searchrepo.Repository) *Service {
	return &Service{search: search}
}

func (s *Service) Search(ctx context.Context, keyword string) ([]model.Bookmark, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil, apperror.BadRequest("search keyword is required")
	}
	if utf8.RuneCountInString(keyword) > maxKeywordLength {
		return nil, apperror.BadRequest("search keyword must not exceed 100 characters")
	}

	bookmarks, err := s.search.Search(ctx, keyword)
	if err != nil {
		if appErr := apperror.As(err); appErr != nil {
			return nil, appErr
		}
		return nil, apperror.Internal("search bookmarks", err)
	}
	return bookmarks, nil
}
