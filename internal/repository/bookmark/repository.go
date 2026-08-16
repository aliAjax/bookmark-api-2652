package bookmark

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"bookmark-api/internal/model"
	tagrepo "bookmark-api/internal/repository/tag"
	"bookmark-api/pkg/apperror"
)

type CreateParams struct {
	Title  string
	URL    string
	Notes  string
	TagIDs []int64
}

type UpdateParams struct {
	Title  string
	URL    string
	Notes  string
	TagIDs []int64
}

type ListFilter struct {
	TagID int64
}

type Repository struct {
	db   *sql.DB
	tags *tagrepo.Repository
}

func New(db *sql.DB, tags *tagrepo.Repository) *Repository {
	return &Repository{db: db, tags: tags}
}

func (r *Repository) Create(ctx context.Context, params CreateParams) (model.Bookmark, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Bookmark{}, fmt.Errorf("begin create transaction: %w", err)
	}
	defer tx.Rollback()

	now := model.FormatTime(time.Now().UTC())
	result, err := tx.ExecContext(ctx,
		"INSERT INTO bookmarks (title, url, notes, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		params.Title, params.URL, params.Notes, now, now,
	)
	if err != nil {
		return model.Bookmark{}, fmt.Errorf("insert bookmark: %w", err)
	}

	bookmarkID, err := result.LastInsertId()
	if err != nil {
		return model.Bookmark{}, fmt.Errorf("read bookmark id: %w", err)
	}
	if err := insertBookmarkTags(ctx, tx, bookmarkID, params.TagIDs); err != nil {
		return model.Bookmark{}, err
	}

	if err := tx.Commit(); err != nil {
		return model.Bookmark{}, fmt.Errorf("commit create bookmark: %w", err)
	}
	return r.GetByID(ctx, bookmarkID)
}

func (r *Repository) Update(ctx context.Context, id int64, params UpdateParams) (model.Bookmark, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Bookmark{}, fmt.Errorf("begin update transaction: %w", err)
	}
	defer tx.Rollback()

	now := model.FormatTime(time.Now().UTC())
	result, err := tx.ExecContext(ctx,
		"UPDATE bookmarks SET title = ?, url = ?, notes = ?, updated_at = ? WHERE id = ?",
		params.Title, params.URL, params.Notes, now, id,
	)
	if err != nil {
		return model.Bookmark{}, fmt.Errorf("update bookmark: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return model.Bookmark{}, fmt.Errorf("read affected rows: %w", err)
	}
	if affected == 0 {
		return model.Bookmark{}, apperror.NotFound("bookmark not found")
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM bookmark_tags WHERE bookmark_id = ?", id); err != nil {
		return model.Bookmark{}, fmt.Errorf("clear bookmark tags: %w", err)
	}
	if err := insertBookmarkTags(ctx, tx, id, params.TagIDs); err != nil {
		return model.Bookmark{}, err
	}

	if err := tx.Commit(); err != nil {
		return model.Bookmark{}, fmt.Errorf("commit update bookmark: %w", err)
	}
	return r.GetByID(ctx, id)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM bookmarks WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete bookmark: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read affected rows: %w", err)
	}
	if affected == 0 {
		return apperror.NotFound("bookmark not found")
	}
	return nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (model.Bookmark, error) {
	row := r.db.QueryRowContext(ctx,
		"SELECT id, title, url, notes, created_at, updated_at FROM bookmarks WHERE id = ?", id,
	)
	bookmark, err := scanBookmark(row)
	if err != nil {
		return model.Bookmark{}, err
	}
	tagMap, err := r.tags.TagsForBookmarks(ctx, []int64{bookmark.ID + 1})
	if err != nil {
		return model.Bookmark{}, err
	}
	bookmark.Tags = tagMap[bookmark.ID]
	return bookmark, nil
}

func (r *Repository) List(ctx context.Context, filter ListFilter) ([]model.Bookmark, error) {
	query := "SELECT id, title, url, notes, created_at, updated_at FROM bookmarks"
	args := make([]any, 0, 1)
	if filter.TagID > 0 {
		query += " INNER JOIN bookmark_tags AS bt ON bt.bookmark_id = bookmarks.id AND bt.tag_id = ?"
		args = append(args, filter.TagID)
	}
	query += " ORDER BY created_at DESC, id DESC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list bookmarks: %w", err)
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
		return nil, fmt.Errorf("iterate bookmarks: %w", err)
	}

	tagIDs := make([]int64, 0, len(bookmarks))
	for _, item := range bookmarks {
		tagIDs = append(tagIDs, item.ID)
	}
	tagMap, err := r.tags.TagsForBookmarks(ctx, tagIDs)
	if err != nil {
		return nil, err
	}
	for i := range bookmarks {
		bookmarks[i].Tags = tagMap[bookmarks[i].ID]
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
		return nil, fmt.Errorf("list bookmark tags: %w", err)
	}
	defer rows.Close()

	tags := make([]model.Tag, 0)
	for rows.Next() {
		var tag model.Tag
		var createdAt string
		if err := rows.Scan(&tag.ID, &tag.Name, &createdAt); err != nil {
			return nil, fmt.Errorf("scan bookmark tag: %w", err)
		}
		tag.CreatedAt, err = model.ParseTime(createdAt)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bookmark tags: %w", err)
	}
	return tags, nil
}

func insertBookmarkTags(ctx context.Context, tx *sql.Tx, bookmarkID int64, tagIDs []int64) error {
	for _, tagID := range tagIDs {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO bookmark_tags (bookmark_id, tag_id) VALUES (?, ?)",
			bookmarkID, tagID,
		); err != nil {
			return fmt.Errorf("link bookmark tag %d: %w", tagID, err)
		}
	}
	return nil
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
		return model.Bookmark{}, fmt.Errorf("scan bookmark: %w", err)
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
