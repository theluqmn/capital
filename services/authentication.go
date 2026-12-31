// functions for authentication-related services
package services

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const SessionTTL = 24 * time.Hour

var ErrInvalidCredentials = errors.New("Invalid username or password")

// hash token
func hashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

// generate session token
func generateSessionToken() (rawToken string, tokenHash string, err error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", "", fmt.Errorf("Error generating token: %w", err)
	}

	rawToken = base64.RawURLEncoding.EncodeToString(buffer)
	return rawToken, hashToken(rawToken), nil
}

// create an admin account
func AdminCreate(db *sql.DB, username string, password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("Error hashing password: %w", err)
	}

	if _, err := db.Exec(
		"INSERT INTO admins (username, password) VALUES (?,?);",
		username, string(hashed),
	); err != nil {
		return fmt.Errorf("Error creating admin: %w", err)
	}

	return nil
}

// count existing admin accounts
// func AdminCount(db *sql.DB) (int, error) {
// 	var count int
// 	if err := db.QueryRow("SELECT COUNT(*) FROM admins;").Scan(&count); err != nil {
// 		return 0, fmt.Errorf("Error counting admins: %w", err)
// 	}
// 	return count, nil
// }

// verify username and password
func AdminAuthenticate(db *sql.DB, username string, password string) (string, error) {
	var storedUser string
	var storedHash string

	err := db.QueryRow(
		"SELECT username, password FROM admins WHERE username = ?;",
		username,
	).Scan(&storedUser, &storedHash)
	if errors.Is(err, sql.ErrNoRows) {
		// dummy compare to keep response timing consistent
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$10$7EqJtq98hPqEX7fNZaFWoOHi7b2z9x9V3K6q8J2yG4mP1nR5sT8uW"), []byte(password))
		return "", ErrInvalidCredentials
	}
	if err != nil {
		return "", fmt.Errorf("Error querying admins: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return storedUser, nil
}

// create a new server-side session and return cookie token
func SessionCreate(db *sql.DB, username string, ttl time.Duration) (rawToken string, expiresAt time.Time, err error) {
	rawToken, tokenHash, err := generateSessionToken()
	if err != nil {
		return "", time.Time{}, err
	}

	now := time.Now().UTC()
	expiresAt = now.Add(ttl)

	if _, err = db.Exec(
		"INSERT INTO sessions (token_hash, username, expires_at, created_at) VALUES (?,?,?,?);",
		tokenHash, username, expiresAt.Unix(), now.Unix(),
	); err != nil {
		return "", time.Time{}, fmt.Errorf("Error inserting session: %w", err)
	}

	return rawToken, expiresAt, nil
}

// check if rawToken maps to non-expired session then returns username
func SessionValidate(db *sql.DB, rawToken string) (string, bool, error) {
	tokenHash := hashToken(rawToken)
	nowUnix := time.Now().UTC().Unix()

	var username string
	var expiresAt int64

	err := db.QueryRow(
		"SELECT username, expires_at FROM sessions WHERE token_hash = ?;",
		tokenHash,
	).Scan(&username, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("Error querying sessions: %w", err)
	}

	if expiresAt <= nowUnix {
		_, _ = db.Exec("DELETE FROM sessions WHERE token_hash = ?;", tokenHash)
		return "", false, nil
	}

	return username, true, nil
}

// delete a session (for logouts)
func SessionDelete(db *sql.DB, rawToken string) error {
	if _, err := db.Exec(
		"DELETE FROM sessions WHERE token_hash = ?;",
		hashToken(rawToken),
	); err != nil {
		return fmt.Errorf("Error deleting session: %w", err)
	}

	return nil
}

// delete expired sessions from database
func SessionCleanupExpired(db *sql.DB) error {
	if _, err := db.Exec(
		"DELETE FROM sessions WHERE expires_at <= ?;",
		time.Now().UTC().Unix(),
	); err != nil {
		return fmt.Errorf("Error cleaning up expired sessions: %w", err)
	}

	return nil
}