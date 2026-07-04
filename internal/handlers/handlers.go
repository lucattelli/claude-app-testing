package handlers

import (
	"database/sql"
	"net/http"

	"github.com/lucattelli/followup/internal/auth"
	"github.com/lucattelli/followup/internal/web"
)

type Handler struct {
	DB           *sql.DB
	Templates    *web.Templates
	CookieSecure bool
}

func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()

	// Auth (public)
	mux.HandleFunc("GET /register", h.ShowRegister)
	mux.HandleFunc("POST /register", h.Register)
	mux.HandleFunc("GET /login", h.ShowLogin)
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("POST /logout", h.requireAuth(h.Logout))

	// Items (protected)
	mux.HandleFunc("GET /{$}", h.requireAuth(h.Dashboard))
	mux.HandleFunc("GET /items/new", h.requireAuth(h.ShowNewItem))
	mux.HandleFunc("POST /items", h.requireAuth(h.CreateItem))
	mux.HandleFunc("GET /items/{id}", h.requireAuth(h.ShowItem))
	mux.HandleFunc("POST /items/{id}/updates", h.requireAuth(h.AddUpdate))
	mux.HandleFunc("POST /items/{id}/close", h.requireAuth(h.CloseItem))
	mux.HandleFunc("POST /items/{id}/reopen", h.requireAuth(h.ReopenItem))
	mux.HandleFunc("GET /archive", h.requireAuth(h.Archive))

	// Static assets (embedded)
	mux.Handle("GET /static/", http.FileServerFS(web.StaticFS))

	return mux
}

func (h *Handler) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return auth.RequireAuth(h.DB, next)
}
