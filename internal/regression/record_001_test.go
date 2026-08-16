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

type responseEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func newBookmarkAPIServer(t *testing.T) *httptest.Server {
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

func doJSONRequest(t *testing.T, method, url string, body any) (*http.Response, responseEnvelope) {
	t.Helper()
	var payload bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&payload).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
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
	var envelope responseEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return resp, envelope
}

func TestMissingBookmarkReturns404(t *testing.T) {
	srv := newBookmarkAPIServer(t)

	resp, envelope := doJSONRequest(t, http.MethodGet, srv.URL+"/api/v1/bookmarks/999", nil)
	if resp.StatusCode != http.StatusNotFound || envelope.Code != 40400 {
		t.Fatalf("GET missing bookmark: status=%d code=%d message=%s", resp.StatusCode, envelope.Code, envelope.Message)
	}

	resp, envelope = doJSONRequest(t, http.MethodDelete, srv.URL+"/api/v1/bookmarks/999", nil)
	if resp.StatusCode != http.StatusNotFound || envelope.Code != 40400 {
		t.Fatalf("DELETE missing bookmark: status=%d code=%d message=%s", resp.StatusCode, envelope.Code, envelope.Message)
	}

	resp, envelope = doJSONRequest(t, http.MethodPut, srv.URL+"/api/v1/bookmarks/999", map[string]any{
		"title": "Missing",
		"url":   "https://example.com/",
		"notes": "",
		"tags":  []string{},
	})
	if resp.StatusCode != http.StatusNotFound || envelope.Code != 40400 {
		t.Fatalf("PUT missing bookmark: status=%d code=%d message=%s", resp.StatusCode, envelope.Code, envelope.Message)
	}
}
