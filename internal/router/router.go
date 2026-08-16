package router

import (
	"database/sql"
	"log"
	"net/http"
	"runtime/debug"
	"time"

	"bookmark-api/pkg/response"

	bookmarkhandler "bookmark-api/internal/handler/bookmark"
	searchhandler "bookmark-api/internal/handler/search"
	taghandler "bookmark-api/internal/handler/tag"
	bookmarkrepo "bookmark-api/internal/repository/bookmark"
	searchrepo "bookmark-api/internal/repository/search"
	tagrepo "bookmark-api/internal/repository/tag"
	bookmarkservice "bookmark-api/internal/service/bookmark"
	searchservice "bookmark-api/internal/service/search"
	tagservice "bookmark-api/internal/service/tag"
)

func New(db *sql.DB) http.Handler {
	tagRepo := tagrepo.New(db)
	bookmarkRepo := bookmarkrepo.New(db, tagRepo)
	searchRepo := searchrepo.New(db, tagRepo)

	tagSvc := tagservice.New(tagRepo)
	bookmarkSvc := bookmarkservice.New(bookmarkRepo, tagRepo)
	searchSvc := searchservice.New(searchRepo)

	tagHandler := taghandler.New(tagSvc)
	bookmarkHandler := bookmarkhandler.New(bookmarkSvc)
	searchHandler := searchhandler.New(searchSvc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /api/v1/tags", tagHandler.List)
	mux.HandleFunc("POST /api/v1/tags", tagHandler.Create)

	mux.HandleFunc("GET /api/v1/bookmarks", bookmarkHandler.List)
	mux.HandleFunc("POST /api/v1/bookmarks", bookmarkHandler.Create)
	mux.HandleFunc("GET /api/v1/bookmarks/{id}", bookmarkHandler.Get)
	mux.HandleFunc("PUT /api/v1/bookmarks/{id}", bookmarkHandler.Update)
	mux.HandleFunc("DELETE /api/v1/bookmarks/{id}", bookmarkHandler.Delete)

	mux.HandleFunc("GET /api/v1/search", searchHandler.Search)

	return requestLogger(recoverer(mux))
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic recovered: %v\n%s", rec, debug.Stack())
				response.Error(w, http.StatusInternalServerError, 50000, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
