package search

import (
	"net/http"

	searchservice "bookmark-api/internal/service/search"
	"bookmark-api/pkg/httputil"
	"bookmark-api/pkg/response"
)

type Handler struct {
	search *searchservice.Service
}

func New(search *searchservice.Service) *Handler {
	return &Handler{search: search}
}

func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	bookmarks, err := h.search.Search(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		httputil.WriteError(w, err)
		return
	}
	response.Success(w, bookmarks)
}
