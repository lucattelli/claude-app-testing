package models

import (
	"database/sql"
	"time"
)

type Update struct {
	ID           int64
	ItemID       int64
	Body         string
	FollowUpDate string
	CreatedAt    string
}

// CreateUpdate adds a new update to an item and advances the item's
// next_follow_up_date to match, so the dashboard sort always reflects the
// most recently stated follow-up date.
func CreateUpdate(db *sql.DB, itemID int64, body, followUpDate string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`INSERT INTO updates (item_id, body, follow_up_date) VALUES (?, ?, ?)`,
		itemID, body, followUpDate); err != nil {
		return err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.Exec(`UPDATE items SET next_follow_up_date = ?, updated_at = ? WHERE id = ?`,
		followUpDate, now, itemID); err != nil {
		return err
	}

	return tx.Commit()
}

func ListUpdatesForItem(db *sql.DB, itemID int64) ([]Update, error) {
	rows, err := db.Query(`SELECT id, item_id, body, follow_up_date, created_at
		FROM updates WHERE item_id = ? ORDER BY created_at DESC, id DESC`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var updates []Update
	for rows.Next() {
		var u Update
		if err := rows.Scan(&u.ID, &u.ItemID, &u.Body, &u.FollowUpDate, &u.CreatedAt); err != nil {
			return nil, err
		}
		updates = append(updates, u)
	}
	return updates, rows.Err()
}
