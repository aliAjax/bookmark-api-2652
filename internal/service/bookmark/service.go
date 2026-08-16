package bookmark

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"

	"bookmark-api/internal/contextutil"
	"bookmark-api/internal/model"
	bookmarkrepo "bookmark-api/internal/repository/bookmark"
	tagrepo "bookmark-api/internal/repository/tag"
	"bookmark-api/pkg/apperror"
)

const (
	maxTitleLength = 200
	maxNotesLength = 5000
	maxTagLength   = 50
	maxTagsPerItem = 20
)

type CreateInput struct {
	Title string
	URL   string
	Notes string
	Tags  []string
}

type UpdateInput struct {
	Title string
	URL   string
	Notes string
	Tags  []string
}

type Service struct {
	bookmarks *bookmarkrepo.Repository
	tags      *tagrepo.Repository
}

func New(bookmarks *bookmarkrepo.Repository, tags *tagrepo.Repository) *Service {
	return &Service{bookmarks: bookmarks, tags: tags}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (model.Bookmark, error) {
	clean, err := validateInput(input.Title, input.URL, input.Notes, input.Tags)
	if err != nil {
		return model.Bookmark{}, err
	}

	tagIDs, err := s.resolveTagIDs(ctx, clean.Tags)
	if err != nil {
		return model.Bookmark{}, err
	}

	bookmark, err := s.bookmarks.Create(ctx, bookmarkrepo.CreateParams{
		Title:  clean.Title,
		URL:    clean.URL,
		Notes:  clean.Notes,
		TagIDs: tagIDs,
	})
	if err != nil {
		return model.Bookmark{}, wrapInternal("create bookmark", err)
	}
	return bookmark, nil
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (model.Bookmark, error) {
	clean, err := validateInput(input.Title, input.URL, input.Notes, input.Tags)
	if err != nil {
		return model.Bookmark{}, err
	}

	tagIDs, err := s.resolveTagIDs(ctx, clean.Tags)
	if err != nil {
		return model.Bookmark{}, err
	}

	bookmark, err := s.bookmarks.Update(ctx, id, bookmarkrepo.UpdateParams{
		Title:  clean.Title,
		URL:    clean.URL,
		Notes:  clean.Notes,
		TagIDs: tagIDs,
	})
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			return model.Bookmark{}, appErr
		}
		return model.Bookmark{}, apperror.Internal("update bookmark", err)
	}
	return bookmark, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if err := s.bookmarks.Delete(ctx, id); err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			return appErr
		}
		return apperror.Internal("delete bookmark", err)
	}
	return nil
}

func (s *Service) Get(ctx context.Context, id int64) (model.Bookmark, error) {
	bookmark, err := s.bookmarks.GetByID(ctx, id)
	if err != nil {
		if appErr, ok := err.(*apperror.AppError); ok {
			return model.Bookmark{}, appErr
		}
		return model.Bookmark{}, apperror.Internal("get bookmark", err)
	}
	return bookmark, nil
}

func (s *Service) List(ctx context.Context, tagName string) ([]model.Bookmark, error) {
	filter := bookmarkrepo.ListFilter{}
	if tagName = strings.TrimSpace(tagName); tagName != "" {
		tag, err := s.tags.FindByName(ctx, tagName)
		if err != nil {
			var appErr *apperror.AppError
			if errors.As(err, &appErr) && appErr.Status == 404 {
				return []model.Bookmark{}, nil
			}
			return nil, apperror.Internal("resolve tag filter", err)
		}
		filter.TagID = tag.ID
	}

	bookmarks, err := s.bookmarks.List(contextutil.Detach(ctx), filter)
	if err != nil {
		return nil, apperror.Internal("list bookmarks", err)
	}
	return bookmarks, nil
}

type cleanInput struct {
	Title string
	URL   string
	Notes string
	Tags  []string
}

func validateInput(title, rawURL, notes string, tags []string) (cleanInput, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return cleanInput{}, apperror.BadRequest("title is required")
	}
	if utf8.RuneCountInString(title) > maxTitleLength {
		return cleanInput{}, apperror.BadRequest(fmt.Sprintf("title must not exceed %d characters", maxTitleLength))
	}

	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return cleanInput{}, apperror.BadRequest("url is required")
	}
	if utf8.RuneCountInString(rawURL) > 2048 {
		return cleanInput{}, apperror.BadRequest("url is too long")
	}
	if err := validateURL(rawURL); err != nil {
		return cleanInput{}, apperror.BadRequest(err.Error())
	}

	if utf8.RuneCountInString(notes) > maxNotesLength {
		return cleanInput{}, apperror.BadRequest(fmt.Sprintf("notes must not exceed %d characters", maxNotesLength))
	}
	notes = strings.TrimSpace(notes)

	cleanTags, err := normalizeTags(tags)
	if err != nil {
		return cleanInput{}, err
	}

	return cleanInput{Title: title, URL: rawURL, Notes: notes, Tags: cleanTags}, nil
}

func validateURL(rawURL string) error {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("url is not valid")
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("url must use http or https and include a host")
	}
	return nil
}

func normalizeTags(tags []string) ([]string, error) {
	if len(tags) > maxTagsPerItem {
		return nil, apperror.BadRequest(fmt.Sprintf("at most %d tags are allowed", maxTagsPerItem))
	}

	seen := make(map[string]struct{}, len(tags))
	normalized := make([]string, 0, len(tags))
	for _, raw := range tags {
		name := strings.TrimSpace(raw)
		if name == "" {
			return nil, apperror.BadRequest("tag name must not be empty")
		}
		if utf8.RuneCountInString(name) > maxTagLength {
			return nil, apperror.BadRequest(fmt.Sprintf("tag name must not exceed %d characters", maxTagLength))
		}
		key := strings.ToLower(name)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, name)
	}
	return normalized, nil
}

func (s *Service) resolveTagIDs(ctx context.Context, names []string) ([]int64, error) {
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		tag, err := s.tags.Create(ctx, name)
		if err != nil {
			if appErr, ok := err.(*apperror.AppError); ok {
				return nil, appErr
			}
			return nil, apperror.Internal("resolve tag", err)
		}
		ids = append(ids, tag.ID)
	}
	return ids, nil
}

func wrapInternal(action string, err error) error {
	if appErr, ok := err.(*apperror.AppError); ok {
		return appErr
	}
	return apperror.Internal(action, err)
}
