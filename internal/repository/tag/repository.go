package tag

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"bookmark-api/internal/model"
	"bookmark-api/pkg/apperror"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context) ([]model.Tag, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, name, created_at FROM tags ORDER BY name COLLATE NOCASE")
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer rows.Close()

	tags := make([]model.Tag, 0)
	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tags: %w", err)
	}
	return tags, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (model.Tag, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, name, created_at FROM tags WHERE id = ?", id)
	return scanTag(row)
}

func (r *Repository) FindByName(ctx context.Context, name string) (model.Tag, error) {
	row := r.db.QueryRowContext(ctx, "SELECT id, name, created_at FROM tags WHERE name = ? COLLATE NOCASE", strings.TrimSpace(name))
	return scanTag(row)
}

func (r *Repository) Create(ctx context.Context, name string) (model.Tag, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.Tag{}, apperror.BadRequest("tag name is required")
	}

	tag, err := r.FindByName(ctx, name)
	if err == nil {
		return tag, nil
	}
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) || appErr.Status != 404 {
		return model.Tag{}, err
	}

	now := model.FormatTime(timeNow())
	result, err := r.db.ExecContext(ctx, "INSERT INTO tags (name, created_at) VALUES (?, ?)", name, now)
	if err != nil {
		if isUniqueConstraint(err) {
			return r.FindByName(ctx, name)
		}
		return model.Tag{}, fmt.Errorf("insert tag: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.Tag{}, fmt.Errorf("read tag id: %w", err)
	}
	createdAt, _ := model.ParseTime(now)
	return model.Tag{ID: id, Name: name, CreatedAt: createdAt}, nil
}

func (r *Repository) TagsForBookmarks(ctx context.Context, bookmarkIDs []int64) (map[int64][]model.Tag, error) {
	result := make(map[int64][]model.Tag, len(bookmarkIDs))
	for _, bookmarkID := range bookmarkIDs {
		tags := make([]model.Tag, 0)
		rows, err := r.db.QueryContext(ctx, `
			SELECT t.id, t.name, t.created_at
			FROM tags AS t
			INNER JOIN bookmark_tags AS bt ON bt.tag_id = t.id
			WHERE bt.bookmark_id = ?
			ORDER BY t.name COLLATE NOCASE`, bookmarkID,
		)
		if err != nil {
			return nil, fmt.Errorf("list bookmark tags: %w", err)
		}
		for rows.Next() {
			var tag model.Tag
			var createdAt string
			if err := rows.Scan(&tag.ID, &tag.Name, &createdAt); err != nil {
				_ = rows.Close()
				return nil, fmt.Errorf("scan bookmark tag: %w", err)
			}
			tag.CreatedAt, err = model.ParseTime(createdAt)
			if err != nil {
				_ = rows.Close()
				return nil, err
			}
			tags = append(tags, tag)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("iterate bookmark tags: %w", err)
		}
		_ = rows.Close()
		result[bookmarkID] = tags
	}
	return result, nil
}

func timeNow() time.Time {
	return time.Now().UTC()
}

func isUniqueConstraint(err error) bool {
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "unique constraint") || strings.Contains(text, "constraint failed")
}

type scanner interface {
	Scan(dest ...any) error
}

func scanTag(row scanner) (model.Tag, error) {
	var tag model.Tag
	var createdAt string
	if err := row.Scan(&tag.ID, &tag.Name, &createdAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Tag{}, apperror.NotFound("tag not found")
		}
		return model.Tag{}, fmt.Errorf("scan tag: %w", err)
	}

	parsed, err := model.ParseTime(createdAt)
	if err != nil {
		return model.Tag{}, err
	}
	tag.CreatedAt = parsed
	return tag, nil
}
