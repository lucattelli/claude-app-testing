package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/lucattelli/followup/internal/auth"
	"github.com/lucattelli/followup/internal/models"
)

type authFormData struct {
	User  *models.User
	Email string
	Error string
}

func (h *Handler) ShowRegister(w http.ResponseWriter, r *http.Request) {
	h.Templates.Render(w, "register.html", authFormData{})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	password := r.FormValue("password")

	if email == "" || !strings.Contains(email, "@") {
		h.Templates.Render(w, "register.html", authFormData{Email: email, Error: "Enter a valid email address."})
		return
	}
	if len(password) < 8 {
		h.Templates.Render(w, "register.html", authFormData{Email: email, Error: "Password must be at least 8 characters."})
		return
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	user, err := models.CreateUser(h.DB, email, hash)
	if errors.Is(err, models.ErrEmailTaken) {
		h.Templates.Render(w, "register.html", authFormData{Email: email, Error: "That email is already registered."})
		return
	}
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	h.startSession(w, user.ID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) ShowLogin(w http.ResponseWriter, r *http.Request) {
	h.Templates.Render(w, "login.html", authFormData{})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(strings.ToLower(r.FormValue("email")))
	password := r.FormValue("password")

	user, err := models.GetUserByEmail(h.DB, email)
	if err != nil || !auth.CheckPassword(user.PasswordHash, password) {
		h.Templates.Render(w, "login.html", authFormData{Email: email, Error: "Invalid email or password."})
		return
	}

	h.startSession(w, user.ID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if token, ok := auth.ReadSessionCookie(r); ok {
		_ = models.DeleteSession(h.DB, token)
	}
	auth.ClearSessionCookie(w, h.CookieSecure)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handler) startSession(w http.ResponseWriter, userID int64) {
	token, err := auth.NewSessionToken()
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if err := models.CreateSession(h.DB, token, userID, time.Now().Add(auth.SessionDuration)); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	auth.SetSessionCookie(w, token, h.CookieSecure)
}
