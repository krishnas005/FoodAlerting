package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log/slog"
	"time"

	"foodalert/internal/apperr"

	"github.com/jackc/pgx/v5"
)

type User struct {
	ID           string `json:"id" db:"id"`
	Name         string `json:"name" db:"name"`
	Email        string `json:"email" db:"email"`
	Role         string `json:"role" db:"role"`
	PasswordHash string `json:"-" db:"password_hash"`
}

const userColumns = `id, name, email, role, password_hash`

func (s *Store) CreateUser(ctx context.Context, name, email, hash, role string) (User, error) {
	u, err := one[User](ctx, s.DB, nil,
		`INSERT INTO users (name, email, password_hash, role) VALUES ($1, $2, $3, $4) RETURNING `+userColumns,
		name, email, hash, role)
	if violates(err, "users_email_key") {
		return User{}, apperr.ErrEmailTaken
	}
	return u, err
}

func (s *Store) UserByEmail(ctx context.Context, email string) (User, error) {
	return one[User](ctx, s.DB, apperr.ErrCredentials, `SELECT `+userColumns+` FROM users WHERE email = $1`, email)
}

func (s *Store) UserByID(ctx context.Context, id string) (User, error) {
	return one[User](ctx, s.DB, apperr.Unauthorized("This account no longer exists."),
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id)
}

// A page reload can lose the new cookie, so a just-used token is accepted briefly.
// Any later reuse is treated as theft.
const reuseGrace = 10 * time.Second

var errSessionEnded = apperr.Unauthorized("Your session has ended. Please log in again.")

// sha256 is enough for a random 256-bit token
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func addToken(ctx context.Context, tx pgx.Tx, sessionID string) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	_, err := tx.Exec(ctx, `INSERT INTO refresh_tokens (token_hash, session_id) VALUES ($1, $2)`,
		hashToken(token), sessionID)
	return token, err
}

func (s *Store) StartSession(ctx context.Context, userID string, lifetime time.Duration) (token string, err error) {
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM auth_sessions WHERE user_id = $1 AND expires_at <= now()`, userID); err != nil {
			return err
		}
		var sessionID string
		err := tx.QueryRow(ctx, `INSERT INTO auth_sessions (user_id, expires_at) VALUES ($1, $2) RETURNING id`,
			userID, time.Now().Add(lifetime)).Scan(&sessionID)
		if err != nil {
			return err
		}
		token, err = addToken(ctx, tx, sessionID)
		return err
	})
	return token, err
}

type Rotated struct {
	User      User
	Token     string
	ExpiresAt time.Time
}

func (s *Store) Rotate(ctx context.Context, token string) (Rotated, error) {
	var out Rotated
	reused := false
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var sessionID, userID string
		var revoked bool
		err := tx.QueryRow(ctx, `
			SELECT s.id, s.user_id, s.expires_at, s.revoked_at IS NOT NULL
			FROM refresh_tokens t JOIN auth_sessions s ON s.id = t.session_id
			WHERE t.token_hash = $1 FOR UPDATE OF s`, hashToken(token)).Scan(&sessionID, &userID, &out.ExpiresAt, &revoked)
		if errors.Is(err, pgx.ErrNoRows) {
			return apperr.Unauthorized("Please log in again.")
		}
		if err != nil {
			return err
		}
		if revoked || !out.ExpiresAt.After(time.Now()) {
			return errSessionEnded
		}

		var usedAt *time.Time
		if err := tx.QueryRow(ctx, `SELECT used_at FROM refresh_tokens WHERE token_hash = $1`,
			hashToken(token)).Scan(&usedAt); err != nil {
			return err
		}
		if usedAt != nil && time.Since(*usedAt) > reuseGrace {
			reused = true // commit the revoke, then fail
			slog.Warn("refresh token reused; session revoked", "session", sessionID)
			_, err := tx.Exec(ctx, `UPDATE auth_sessions SET revoked_at = now() WHERE id = $1`, sessionID)
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET used_at = coalesce(used_at, now()) WHERE token_hash = $1`,
			hashToken(token)); err != nil {
			return err
		}
		if out.Token, err = addToken(ctx, tx, sessionID); err != nil {
			return err
		}
		out.User, err = one[User](ctx, tx, errSessionEnded, `SELECT `+userColumns+` FROM users WHERE id = $1`, userID)
		return err
	})
	if err == nil && reused {
		err = errSessionEnded
	}
	return out, err
}

func (s *Store) EndSession(ctx context.Context, token string) error {
	_, err := s.DB.Exec(ctx, `
		UPDATE auth_sessions SET revoked_at = coalesce(revoked_at, now())
		WHERE id = (SELECT session_id FROM refresh_tokens WHERE token_hash = $1)`, hashToken(token))
	return err
}
