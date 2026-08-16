package tag

import (
	"net/http"

	tagservice "bookmark-api/internal/service/tag"
	"bookmark-api/pkg/httputil"
	"bookmark-api/pkg/response"
)

type Handler struct {
	tags *tagservice.Service
}

func New(tags *tagservice.Service) *Handler {
	return &Handler{tags: tags}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tags, err := h.tags.List(r.Context())
	if err != nil {
		httputil.WriteError(w, err)
		return
	}
	response.Success(w, tags)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	tag, err := h.tags.Create(r.Context(), req.Name)
	if err != nil {
		httputil.WriteError(w, err)
		return
	}
	response.Created(w, tag)
}
