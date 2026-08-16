package regression

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"bookmark-api/internal/database"
	"bookmark-api/internal/router"
)

type bookmarkResponse005 struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type envelope005 struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func newBookmarkAPI005(t *testing.T) *httptest.Server {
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
	srv := httptest.NewServer(router.New(db))
	t.Cleanup(srv.Close)
	return srv
}

func requestJSON005(t *testing.T, method, url string, body any) (*http.Response, envelope005) {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			t.Fatalf("encode request: %v", err)
		}
	}
	req, err := http.NewRequest(method, url, &payload)
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()
	var envelope envelope005
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return resp, envelope
}

func TestTagFilterIsCaseInsensitive(t *testing.T) {
	srv := newBookmarkAPI005(t)
	resp, envelope := requestJSON005(t, http.MethodPost, srv.URL+"/api/v1/bookmarks", map[string]any{
		"title": "Go Site",
		"url":   "https://example.com/bookmark",
		"tags":  []string{"go"},
	})
	if resp.StatusCode != http.StatusCreated || envelope.Code != 0 {
		t.Fatalf("create bookmark: status=%d code=%d message=%s", resp.StatusCode, envelope.Code, envelope.Message)
	}

	resp, envelope = requestJSON005(t, http.MethodGet, srv.URL+"/api/v1/bookmarks?tag=Go", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list bookmarks status=%d", resp.StatusCode)
	}
	var bookmarks []bookmarkResponse005
	if err := json.Unmarshal(envelope.Data, &bookmarks); err != nil {
		t.Fatalf("decode bookmarks: %v", err)
	}
	if len(bookmarks) != 1 || bookmarks[0].Title != "Go Site" {
		t.Fatalf("case-insensitive tag filter returned unexpected results: %#v", bookmarks)
	}
}
