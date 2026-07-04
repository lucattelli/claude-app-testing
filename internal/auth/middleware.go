package auth

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/lucattelli/followup/internal/models"
)

type contextKey int

const userContextKey contextKey = iota

// RequireAuth loads the session cookie, resolves the user, and stores it in
// the request context. Unauthenticated requests are redirected to /login.
func RequireAuth(db *sql.DB, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := ReadSessionCookie(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		user, err := models.GetSessionUser(db, token)
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next(w, r.WithContext(ctx))
	}
}

func CurrentUser(r *http.Request) *models.User {
	user, _ := r.Context().Value(userContextKey).(*models.User)
	return user
}
