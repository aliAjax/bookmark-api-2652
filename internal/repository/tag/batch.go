package tag

import (
	"context"
	"fmt"

	"bookmark-api/internal/model"
)

func (r *Repository) TagsForBookmarks(ctx context.Context, bookmarkIDs []int64) (map[int64][]model.Tag, error) {
	result := make(map[int64][]model.Tag, len(bookmarkIDs))
	for _, bookmarkID := range bookmarkIDs {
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
		tags := make([]model.Tag, 0)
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
