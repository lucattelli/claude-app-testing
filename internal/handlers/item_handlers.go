package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/lucattelli/followup/internal/auth"
	"github.com/lucattelli/followup/internal/models"
)

type dashboardData struct {
	User  *models.User
	Items []models.Item
}

func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	items, err := models.ListItemsForUser(h.DB, user.ID, models.StatusOpen)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.Templates.Render(w, "dashboard.html", dashboardData{User: user, Items: items})
}

type newItemData struct {
	User         *models.User
	Title        string
	Description  string
	Body         string
	FollowUpDate string
	Error        string
}

func (h *Handler) ShowNewItem(w http.ResponseWriter, r *http.Request) {
	h.Templates.Render(w, "item_new.html", newItemData{User: auth.CurrentUser(r)})
}

func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(r)
	title := strings.TrimSpace(r.FormValue("title"))
	description := strings.TrimSpace(r.FormValue("description"))
	body := strings.TrimSpace(r.FormValue("body"))
	followUpDate := r.FormValue("follow_up_date")

	form := newItemData{User: user, Title: title, Description: description, Body: body, FollowUpDate: followUpDate}

	if title == "" {
		form.Error = "Title is required."
		h.Templates.Render(w, "item_new.html", form)
		return
	}
	if !isValidDate(followUpDate) {
		form.Error = "Enter a valid follow-up date."
		h.Templates.Render(w, "item_new.html", form)
		return
	}
	if body == "" {
		body = "Created"
	}

	item, err := models.CreateItem(h.DB, user.ID, title, description, body, followUpDate)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/items/"+strconv.FormatInt(item.ID, 10), http.StatusSeeOther)
}

type itemDetailData struct {
	User         *models.User
	Item         *models.Item
	Updates      []models.Update
	Body         string
	FollowUpDate string
	Error        string
}

func (h *Handler) ShowItem(w http.ResponseWriter, r *http.Request) {
	item, ok := h.loadOwnedItem(w, r)
	if !ok {
		return
	}
	updates, err := models.ListUpdatesForItem(h.DB, item.ID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	h.Templates.Render(w, "item_detail.html", itemDetailData{User: auth.CurrentUser(r), Item: item, Updates: updates})
}

func (h *Handler) AddUpdate(w http.ResponseWriter, r *http.Request) {
	item, ok := h.loadOwnedItem(w, r)
	if !ok {
		return
	}

	body := strings.TrimSpace(r.FormValue("body"))
	followUpDate := r.FormValue("follow_up_date")

	if body == "" || !isValidDate(followUpDate) {
		updates, _ := models.ListUpdatesForItem(h.DB, item.ID)
		h.Templates.Render(w, "item_detail.html", itemDetailData{
			User: auth.CurrentUser(r), Item: item, Updates: updates,
			Body: body, FollowUpDate: followUpDate,
			Error: "Enter an update and a valid follow-up date.",
		})
		return
	}

	if err := models.CreateUpdate(h.DB, item.ID, body, followUpDate); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/items/"+strconv.FormatInt(item.ID, 10), http.StatusSeeOther)
}

func (h *Handler) CloseItem(w http.ResponseWriter, r *http.Request) {
	h.setStatus(w, r, models.StatusClosed)
}

func (h *Handler) ReopenItem(w http.ResponseWriter, r *http.Request) {
	h.setStatus(w, r, models.StatusOpen)
}

func (h *Handler) setStatus(w http.ResponseWriter, r *http.Request, status string) {
	item, ok := h.loadOwnedItem(w, r)
	if !ok {
		return
	}
	if err := models.SetItemStatus(h.DB, item.ID, status); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/items/"+strconv.FormatInt(item.ID, 10), http.StatusSeeOther)
}

// loadOwnedItem loads the item named by the {id} path value and verifies it
// belongs to the current user, writing a 404 (not 403, to avoid leaking
// existence of other users' items) and returning ok=false otherwise.
func (h *Handler) loadOwnedItem(w http.ResponseWriter, r *http.Request) (*models.Item, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return nil, false
	}

	item, err := models.GetItem(h.DB, id)
	if err != nil || item.UserID != auth.CurrentUser(r).ID {
		http.NotFound(w, r)
		return nil, false
	}

	return item, true
}

func isValidDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}
