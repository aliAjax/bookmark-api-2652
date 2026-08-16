package search

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"bookmark-api/internal/model"
	tagrepo "bookmark-api/internal/repository/tag"
	"bookmark-api/pkg/apperror"
)

type Repository struct {
	db   *sql.DB
	tags *tagrepo.Repository
}

func New(db *sql.DB, tags *tagrepo.Repository) *Repository {
	return &Repository{db: db, tags: tags}
}

func (r *Repository) Search(ctx context.Context, keyword string) ([]model.Bookmark, error) {
	pattern := "%" + keyword + "%"
	rows, err := r.db.QueryContext(ctx, `
		SELECT b.id, b.title, b.url, b.notes, b.created_at, b.updated_at
		FROM bookmarks AS b
		LEFT JOIN bookmark_tags AS bt ON bt.bookmark_id = b.id
		LEFT JOIN tags AS t ON t.id = bt.tag_id
		WHERE b.title LIKE ?
		   OR b.url LIKE ?
		   OR b.notes LIKE ?
		   OR t.name LIKE ?
		GROUP BY b.id
		ORDER BY b.created_at DESC, b.id DESC`,
		pattern, pattern, pattern, pattern,
	)
	if err != nil {
		return nil, fmt.Errorf("search bookmarks: %w", err)
	}
	defer rows.Close()

	bookmarks := make([]model.Bookmark, 0)
	for rows.Next() {
		item, err := scanBookmark(rows)
		if err != nil {
			return nil, err
		}
		bookmarks = append(bookmarks, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search results: %w", err)
	}

	if len(bookmarks) > 0 {
		bookmarkIDs := make([]int64, 0, len(bookmarks))
		for _, b := range bookmarks {
			bookmarkIDs = append(bookmarkIDs, b.ID)
		}
		tagMap, err := r.tags.TagsForBookmarks(ctx, bookmarkIDs)
		if err != nil {
			return nil, err
		}
		for i := range bookmarks {
			bookmarks[i].Tags = tagMap[bookmarks[i].ID]
		}
	}
	return bookmarks, nil
}

func (r *Repository) tagsForBookmark(ctx context.Context, bookmarkID int64) ([]model.Tag, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.name, t.created_at
		FROM tags AS t
		INNER JOIN bookmark_tags AS bt ON bt.tag_id = t.id
		WHERE bt.bookmark_id = ?
		ORDER BY t.name COLLATE NOCASE`, bookmarkID,
	)
	if err != nil {
		return nil, fmt.Errorf("list search bookmark tags: %w", err)
	}
	defer rows.Close()

	tags := make([]model.Tag, 0)
	for rows.Next() {
		var tag model.Tag
		var createdAt string
		if err := rows.Scan(&tag.ID, &tag.Name, &createdAt); err != nil {
			return nil, fmt.Errorf("scan search bookmark tag: %w", err)
		}
		tag.CreatedAt, err = model.ParseTime(createdAt)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate search bookmark tags: %w", err)
	}
	return tags, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanBookmark(row scanner) (model.Bookmark, error) {
	var bookmark model.Bookmark
	var createdAt string
	var updatedAt string
	if err := row.Scan(&bookmark.ID, &bookmark.Title, &bookmark.URL, &bookmark.Notes, &createdAt, &updatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Bookmark{}, apperror.NotFound("bookmark not found")
		}
		return model.Bookmark{}, fmt.Errorf("scan search bookmark: %w", err)
	}

	var err error
	bookmark.CreatedAt, err = model.ParseTime(createdAt)
	if err != nil {
		return model.Bookmark{}, err
	}
	bookmark.UpdatedAt, err = model.ParseTime(updatedAt)
	if err != nil {
		return model.Bookmark{}, err
	}
	bookmark.Tags = make([]model.Tag, 0)
	return bookmark, nil
}
