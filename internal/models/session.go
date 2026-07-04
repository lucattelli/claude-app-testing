package models

import (
	"database/sql"
	"errors"
	"time"
)

type Session struct {
	Token     string
	UserID    int64
	CreatedAt string
	ExpiresAt string
}

func CreateSession(db *sql.DB, token string, userID int64, expiresAt time.Time) error {
	_, err := db.Exec(`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, userID, expiresAt.UTC().Format(time.RFC3339))
	return err
}

func GetSessionUser(db *sql.DB, token string) (*User, error) {
	var userID int64
	var expiresAt string
	err := db.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE token = ?`, token).Scan(&userID, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	expiry, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return nil, err
	}
	if time.Now().UTC().After(expiry) {
		_ = DeleteSession(db, token)
		return nil, ErrNotFound
	}

	return GetUserByID(db, userID)
}

func DeleteSession(db *sql.DB, token string) error {
	_, err := db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}

func DeleteExpiredSessions(db *sql.DB) error {
	_, err := db.Exec(`DELETE FROM sessions WHERE expires_at < ?`, time.Now().UTC().Format(time.RFC3339))
	return err
}
