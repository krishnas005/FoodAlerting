package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"foodalert/internal/apperr"
	"foodalert/internal/cache"
	"foodalert/internal/config"
	"foodalert/internal/store"

	"github.com/golang-jwt/jwt/v5"
)

type Server struct {
	cfg   config.Config
	store *store.Store
	menus *cache.Menus
}

type handlerFunc func(w http.ResponseWriter, r *http.Request) error

type userHandler func(w http.ResponseWriter, r *http.Request, user store.User) error

func New(cfg config.Config, st *store.Store, menus *cache.Menus) http.Handler {
	s := &Server{cfg: cfg, store: st, menus: menus}
	mux := http.NewServeMux()
	handle := func(pattern string, h handlerFunc) {
		method, path, _ := strings.Cut(pattern, " ")
		mux.HandleFunc(method+" /api/v1"+path, func(w http.ResponseWriter, r *http.Request) {
			if err := h(w, r); err != nil {
				writeError(w, r, err)
			}
		})
	}
	owner := func(h userHandler) handlerFunc { return s.withRole("owner", h) }
	customer := func(h userHandler) handlerFunc { return s.withRole("customer", h) }

	handle("GET /health", s.health)

	handle("POST /auth/register", s.register)
	handle("POST /auth/login", s.checkOrigin(s.login))
	handle("POST /auth/refresh", s.checkOrigin(s.refresh))
	handle("POST /auth/logout", s.checkOrigin(s.logout))
	handle("GET /auth/me", s.withRole("", s.me))

	handle("GET /restaurants", s.listRestaurants)
	handle("GET /restaurants/{id}", s.getRestaurant)
	handle("GET /restaurants/{id}/menu", s.publicMenu)

	handle("GET /owner/restaurant", owner(s.ownedRestaurant))
	handle("POST /owner/restaurant", owner(s.createRestaurant))
	handle("PATCH /owner/restaurant", owner(s.updateRestaurant))
	handle("GET /owner/menu", owner(s.ownedMenu))
	handle("POST /owner/menu", owner(s.createItem))
	handle("PATCH /owner/menu/{id}", owner(s.editItem))
	handle("DELETE /owner/menu/{id}", owner(s.archiveItem))
	handle("PATCH /owner/menu/{id}/availability", owner(s.setAvailability))
	handle("GET /owner/dashboard", owner(s.dashboard))
	handle("GET /owner/demand", owner(s.demand))

	handle("POST /subscriptions", customer(s.subscribe))
	handle("GET /subscriptions", customer(s.subscriptions))
	handle("DELETE /subscriptions/{id}", customer(s.cancel))
	handle("GET /notifications", customer(s.notifications))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, apperr.New(404, "not_found", "Resource not found."))
	})
	return s.middleware(mux)
}

func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") == s.cfg.FrontendOrigin {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", s.cfg.FrontendOrigin)
			h.Set("Access-Control-Allow-Credentials", "true")
			h.Set("Access-Control-Expose-Headers", "X-Cache")
			h.Add("Vary", "Origin")
			if r.Method == http.MethodOptions {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
				h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		started := time.Now()
		defer func() {
			if p := recover(); p != nil {
				slog.Error("panic", "path", r.URL.Path, "panic", p)
				writeError(w, r, errors.New("panic"))
			}
			slog.Info("request", "method", r.Method, "path", r.URL.Path, "took", time.Since(started))
		}()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Checks the role before the body is read.
func (s *Server) withRole(role string, h userHandler) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			return apperr.Unauthorized("Authentication is required.")
		}
		userID, err := s.parseToken(token)
		if err != nil {
			return err
		}
		user, err := s.store.UserByID(r.Context(), userID)
		if err != nil {
			return err
		}
		if role != "" && user.Role != role {
			return apperr.ErrForbidden
		}
		return h(w, r, user)
	}
}

func (s *Server) parseToken(token string) (string, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return []byte(s.cfg.JWTSecret), nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	switch {
	case errors.Is(err, jwt.ErrTokenExpired):
		return "", apperr.Unauthorized("Your session has expired. Please log in again.")
	case err != nil || !uuidPattern.MatchString(claims.Subject):
		return "", apperr.Unauthorized("Invalid access token.")
	}
	return claims.Subject, nil
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) error {
	if err := s.store.DB.Ping(r.Context()); err != nil {
		slog.Error("health check failed", "error", err)
		return writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unavailable", "database": "down"})
	}
	return writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "up"})
}

func writeJSON(w http.ResponseWriter, status int, body any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("could not write response", "error", err)
	}
	return nil
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		appErr = apperr.New(500, "internal_error", "Something went wrong.")
	}
	if appErr.Status == http.StatusUnauthorized {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	_ = writeJSON(w, appErr.Status, map[string]any{"error": appErr})
}

func decode(w http.ResponseWriter, r *http.Request, into any) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	d.DisallowUnknownFields()
	if err := d.Decode(into); err != nil {
		return apperr.Invalid("Invalid request body: " + strings.TrimPrefix(err.Error(), "json: "))
	}
	if d.Decode(&struct{}{}) != io.EOF {
		return apperr.Invalid("Invalid request body: expected a single JSON object.")
	}
	return nil
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func pathID(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if !uuidPattern.MatchString(id) {
		return "", apperr.Invalid("id: must be a valid UUID")
	}
	return id, nil
}
