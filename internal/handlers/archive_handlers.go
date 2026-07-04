package handlers

import (
	"net/http"

	"github.com/lucattelli/followup/internal/auth"
	"github.com/lucattelli/followup/internal/models"
)

func (h *Handler) Archive(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	items, err := models.ListItemsForUser(h.DB, user.ID, models.StatusClosed)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.Templates.Render(w, "archive.html", dashboardData{User: user, Items: items})
}
