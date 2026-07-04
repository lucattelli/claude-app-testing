package models

import (
	"database/sql"
	"errors"
	"time"
)

const (
	StatusOpen   = "open"
	StatusClosed = "closed"
)

type Item struct {
	ID               int64
	UserID           int64
	Title            string
	Description      string
	Status           string
	NextFollowUpDate string
	CreatedAt        string
	UpdatedAt        string
	ClosedAt         sql.NullString
}

func (i Item) IsOverdue() bool {
	today := time.Now().Format("2006-01-02")
	return i.Status == StatusOpen && i.NextFollowUpDate <= today
}

// CreateItem creates a new open item along with its first update, which
// establishes the item's initial next_follow_up_date.
func CreateItem(db *sql.DB, userID int64, title, description, firstUpdateBody, followUpDate string) (*Item, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`INSERT INTO items (user_id, title, description, status, next_follow_up_date)
		VALUES (?, ?, ?, 'open', ?)`, userID, title, description, followUpDate)
	if err != nil {
		return nil, err
	}
	itemID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(`INSERT INTO updates (item_id, body, follow_up_date) VALUES (?, ?, ?)`,
		itemID, firstUpdateBody, followUpDate); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return GetItem(db, itemID)
}

func GetItem(db *sql.DB, id int64) (*Item, error) {
	item := &Item{}
	err := db.QueryRow(`SELECT id, user_id, title, description, status, next_follow_up_date, created_at, updated_at, closed_at
		FROM items WHERE id = ?`, id).
		Scan(&item.ID, &item.UserID, &item.Title, &item.Description, &item.Status, &item.NextFollowUpDate,
			&item.CreatedAt, &item.UpdatedAt, &item.ClosedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return item, nil
}

func ListItemsForUser(db *sql.DB, userID int64, status string) ([]Item, error) {
	orderBy := "next_follow_up_date ASC, id ASC"
	if status == StatusClosed {
		orderBy = "closed_at DESC, id DESC"
	}
	rows, err := db.Query(`SELECT id, user_id, title, description, status, next_follow_up_date, created_at, updated_at, closed_at
		FROM items WHERE user_id = ? AND status = ? ORDER BY `+orderBy, userID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Item
	for rows.Next() {
		var item Item
		if err := rows.Scan(&item.ID, &item.UserID, &item.Title, &item.Description, &item.Status,
			&item.NextFollowUpDate, &item.CreatedAt, &item.UpdatedAt, &item.ClosedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func SetItemStatus(db *sql.DB, id int64, status string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if status == StatusClosed {
		_, err := db.Exec(`UPDATE items SET status = ?, closed_at = ?, updated_at = ? WHERE id = ?`, status, now, now, id)
		return err
	}
	_, err := db.Exec(`UPDATE items SET status = ?, closed_at = NULL, updated_at = ? WHERE id = ?`, status, now, id)
	return err
}
