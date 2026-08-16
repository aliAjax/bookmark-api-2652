package regression

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"bookmark-api/internal/database"
	bookmarkrepo "bookmark-api/internal/repository/bookmark"
	searchrepo "bookmark-api/internal/repository/search"
	tagrepo "bookmark-api/internal/repository/tag"
	bookmarkservice "bookmark-api/internal/service/bookmark"
	searchservice "bookmark-api/internal/service/search"
	tagservice "bookmark-api/internal/service/tag"
)

func openTestDB003(t *testing.T) *sql.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "bookmark.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	return db
}

func seedBookmark003(t *testing.T, db *sql.DB) {
	t.Helper()
	bookmarkSvc := bookmarkservice.New(bookmarkrepo.New(db), tagrepo.New(db))
	if _, err := bookmarkSvc.Create(context.Background(), bookmarkservice.CreateInput{
		Title: "Go Site",
		URL:   "https://example.com/go",
		Tags:  []string{"go"},
	}); err != nil {
		t.Fatalf("seed bookmark: %v", err)
	}
}

func TestCanceledContextPropagates(t *testing.T) {
	db := openTestDB003(t)
	seedBookmark003(t, db)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	bookmarkSvc := bookmarkservice.New(bookmarkrepo.New(db), tagrepo.New(db))
	if _, err := bookmarkSvc.List(ctx, ""); !errors.Is(err, context.Canceled) {
		t.Fatalf("bookmark list did not propagate cancellation: %v", err)
	}

	tagSvc := tagservice.New(tagrepo.New(db))
	if _, err := tagSvc.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("tag list did not propagate cancellation: %v", err)
	}

	searchSvc := searchservice.New(searchrepo.New(db))
	if _, err := searchSvc.Search(ctx, "site"); !errors.Is(err, context.Canceled) {
		t.Fatalf("search did not propagate cancellation: %v", err)
	}
}
