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

type searchResponse004 struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type envelope004 struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func newBookmarkAPI004(t *testing.T) *httptest.Server {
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

func requestJSON004(t *testing.T, method, url string, body any) (*http.Response, envelope004) {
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
	var envelope envelope004
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return resp, envelope
}

func createBookmark004(t *testing.T, srv *httptest.Server, title string) {
	t.Helper()
	resp, envelope := requestJSON004(t, http.MethodPost, srv.URL+"/api/v1/bookmarks", map[string]any{
		"title": title,
		"url":   "https://example.com/bookmark",
		"tags":  []string{},
	})
	if resp.StatusCode != http.StatusCreated || envelope.Code != 0 {
		t.Fatalf("create bookmark %s: status=%d code=%d message=%s", title, resp.StatusCode, envelope.Code, envelope.Message)
	}
}

func TestSearchTreatsPercentAsLiteral(t *testing.T) {
	srv := newBookmarkAPI004(t)
	createBookmark004(t, srv, "100% done")
	createBookmark004(t, srv, "100x done")

	resp, envelope := requestJSON004(t, http.MethodGet, srv.URL+"/api/v1/search?q=100%25", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("search status=%d", resp.StatusCode)
	}
	var results []searchResponse004
	if err := json.Unmarshal(envelope.Data, &results); err != nil {
		t.Fatalf("decode search results: %v", err)
	}
	if len(results) != 1 || results[0].Title != "100% done" {
		t.Fatalf("literal percent search returned unexpected results: %#v", results)
	}
}
