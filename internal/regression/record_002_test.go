package regression

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"bookmark-api/internal/database"
	"bookmark-api/internal/router"
)

type bookmarkResponse struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
	Tags  []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	} `json:"tags"`
}

type envelope002 struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func newBookmarkAPI002(t *testing.T) *httptest.Server {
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

func requestJSON002(t *testing.T, method, url string, body any) (*http.Response, envelope002) {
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
	var envelope envelope002
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return resp, envelope
}

func createBookmark002(t *testing.T, srv *httptest.Server, title string, tags []string) {
	t.Helper()
	resp, envelope := requestJSON002(t, http.MethodPost, srv.URL+"/api/v1/bookmarks", map[string]any{
		"title": title,
		"url":   "https://example.com/" + title,
		"notes": "",
		"tags":  tags,
	})
	if resp.StatusCode != http.StatusCreated || envelope.Code != 0 {
		t.Fatalf("create bookmark %s: status=%d code=%d message=%s", title, resp.StatusCode, envelope.Code, envelope.Message)
	}
}

func decodeBookmarks002(t *testing.T, raw json.RawMessage) []bookmarkResponse {
	t.Helper()
	var bookmarks []bookmarkResponse
	if err := json.Unmarshal(raw, &bookmarks); err != nil {
		t.Fatalf("decode bookmarks: %v", err)
	}
	return bookmarks
}

func assertTagNames(t *testing.T, bookmark bookmarkResponse, want ...string) {
	t.Helper()
	if len(bookmark.Tags) != len(want) {
		t.Fatalf("bookmark %s tags length=%d want %d: %#v", bookmark.Title, len(bookmark.Tags), len(want), bookmark.Tags)
	}
	got := make([]string, 0, len(bookmark.Tags))
	for _, tag := range bookmark.Tags {
		got = append(got, tag.Name)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("bookmark %s tag[%d]=%q want %q (all=%v)", bookmark.Title, i, got[i], want[i], got)
		}
	}
}

func TestBookmarkAndSearchTagsStayIndependent(t *testing.T) {
	srv := newBookmarkAPI002(t)
	createBookmark002(t, srv, "Go Site", []string{"go"})
	createBookmark002(t, srv, "Dev Site", []string{"dev"})

	resp, envelope := requestJSON002(t, http.MethodGet, srv.URL+"/api/v1/bookmarks", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list bookmarks status=%d", resp.StatusCode)
	}
	bookmarks := decodeBookmarks002(t, envelope.Data)
	byTitle := map[string]bookmarkResponse{}
	for _, bookmark := range bookmarks {
		byTitle[bookmark.Title] = bookmark
	}
	assertTagNames(t, byTitle["Go Site"], "go")
	assertTagNames(t, byTitle["Dev Site"], "dev")

	resp, envelope = requestJSON002(t, http.MethodGet, srv.URL+"/api/v1/bookmarks/1", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get bookmark status=%d", resp.StatusCode)
	}
	var single bookmarkResponse
	if err := json.Unmarshal(envelope.Data, &single); err != nil {
		t.Fatalf("decode single bookmark: %v", err)
	}
	assertTagNames(t, single, "go")

	resp, envelope = requestJSON002(t, http.MethodGet, srv.URL+"/api/v1/search?q="+fmt.Sprintf("%s", "Site"), nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("search status=%d", resp.StatusCode)
	}
	searchResults := decodeBookmarks002(t, envelope.Data)
	searchByTitle := map[string]bookmarkResponse{}
	for _, bookmark := range searchResults {
		searchByTitle[bookmark.Title] = bookmark
	}
	assertTagNames(t, searchByTitle["Go Site"], "go")
	assertTagNames(t, searchByTitle["Dev Site"], "dev")
}
