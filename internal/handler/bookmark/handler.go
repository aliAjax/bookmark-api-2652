package bookmark

import (
	"net/http"

	bookmarkservice "bookmark-api/internal/service/bookmark"
	"bookmark-api/pkg/httputil"
	"bookmark-api/pkg/response"
)

type Handler struct {
	bookmarks *bookmarkservice.Service
}

func New(bookmarks *bookmarkservice.Service) *Handler {
	return &Handler{bookmarks: bookmarks}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string   `json:"title"`
		URL   string   `json:"url"`
		Notes string   `json:"notes"`
		Tags  []string `json:"tags"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	bookmark, err := h.bookmarks.Create(r.Context(), bookmarkservice.CreateInput{
		Title: req.Title,
		URL:   req.URL,
		Notes: req.Notes,
		Tags:  req.Tags,
	})
	if err != nil {
		httputil.WriteError(w, err)
		return
	}
	response.Created(w, bookmark)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := httputil.ParseID(w, r)
	if !ok {
		return
	}

	bookmark, err := h.bookmarks.Get(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, err)
		return
	}
	response.Success(w, bookmark)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	bookmarks, err := h.bookmarks.List(r.Context(), r.URL.Query().Get("tag"))
	if err != nil {
		httputil.WriteError(w, err)
		return
	}
	response.Success(w, bookmarks)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := httputil.ParseID(w, r)
	if !ok {
		return
	}

	var req struct {
		Title string   `json:"title"`
		URL   string   `json:"url"`
		Notes string   `json:"notes"`
		Tags  []string `json:"tags"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	bookmark, err := h.bookmarks.Update(r.Context(), id, bookmarkservice.UpdateInput{
		Title: req.Title,
		URL:   req.URL,
		Notes: req.Notes,
		Tags:  req.Tags,
	})
	if err != nil {
		httputil.WriteError(w, err)
		return
	}
	response.Success(w, bookmark)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := httputil.ParseID(w, r)
	if !ok {
		return
	}

	if err := h.bookmarks.Delete(r.Context(), id); err != nil {
		httputil.WriteError(w, err)
		return
	}
	response.Success(w, nil)
}
