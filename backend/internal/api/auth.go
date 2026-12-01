package api

import (
	"errors"
	"net/http"
	"time"
	"unicode/utf8"

	"foodalert/internal/apperr"
	"foodalert/internal/store"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	refreshCookie    = "refresh_token"
	maxPasswordBytes = 72 // bcrypt ignores anything longer
)

// compared when the email is unknown, so timing doesn't reveal which emails exist
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("no-such-user"), bcrypt.DefaultCost)

type tokenResponse struct {
	AccessToken string     `json:"access_token"`
	TokenType   string     `json:"token_type"`
	User        store.User `json:"user"`
}

// CSRF check for the cookie endpoints
func (s *Server) checkOrigin(h handlerFunc) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		if origin := r.Header.Get("Origin"); origin != "" && origin != s.cfg.FrontendOrigin {
			return apperr.ErrForbidden
		}
		return h(w, r)
	}
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Name, Email, Password, Role string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	var v validator
	name := v.text("name", in.Name, 1, 100)
	email := v.email(in.Email)
	v.oneOf("role", in.Role, "owner", "customer")
	if utf8.RuneCountInString(in.Password) < 8 || len(in.Password) > maxPasswordBytes {
		v.fail("password", "must be at least 8 characters and at most 72 bytes")
	}
	if err := v.err(); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user, err := s.store.CreateUser(r.Context(), name, email, string(hash), in.Role)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, user)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) error {
	var in struct{ Email, Password string }
	if err := decode(w, r, &in); err != nil {
		return err
	}
	var v validator
	user, err := s.store.UserByEmail(r.Context(), v.email(in.Email))
	hash := []byte(user.PasswordHash)
	if errors.Is(err, apperr.ErrCredentials) {
		hash = dummyHash
	} else if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(in.Password)) != nil || user.ID == "" {
		return apperr.ErrCredentials
	}

	if previous, err := r.Cookie(refreshCookie); err == nil {
		if err := s.store.EndSession(r.Context(), previous.Value); err != nil {
			return err
		}
	}
	token, err := s.store.StartSession(r.Context(), user.ID, s.cfg.RefreshTTL)
	if err != nil {
		return err
	}
	s.setCookie(w, token, int(s.cfg.RefreshTTL.Seconds()))
	return s.writeToken(w, user)
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(refreshCookie)
	if err != nil {
		return apperr.Unauthorized("Please log in.")
	}
	rotated, err := s.store.Rotate(r.Context(), cookie.Value)
	if err != nil {
		return err
	}
	s.setCookie(w, rotated.Token, int(time.Until(rotated.ExpiresAt).Seconds()))
	return s.writeToken(w, rotated.User)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) error {
	if cookie, err := r.Cookie(refreshCookie); err == nil {
		if err := s.store.EndSession(r.Context(), cookie.Value); err != nil {
			return err
		}
	}
	s.setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) me(w http.ResponseWriter, _ *http.Request, user store.User) error {
	return writeJSON(w, http.StatusOK, user)
}

func (s *Server) setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookie,
		Value:    value,
		Path:     "/api/v1/auth",
		MaxAge:   maxAge,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   s.cfg.Env != "development",
	})
}

func (s *Server) writeToken(w http.ResponseWriter, user store.User) error {
	now := time.Now()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   user.ID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.AccessTTL)),
	}).SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, tokenResponse{AccessToken: token, TokenType: "bearer", User: user})
}
