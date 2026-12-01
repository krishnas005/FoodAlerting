package api

import (
	"net/http"

	"foodalert/internal/store"
)

func (s *Server) subscribe(w http.ResponseWriter, r *http.Request, u store.User) error {
	var in struct {
		ItemID string `json:"item_id"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	var v validator
	if !uuidPattern.MatchString(in.ItemID) {
		v.fail("item_id", "must be a valid UUID")
		return v.err()
	}
	subscription, created, err := s.store.Subscribe(r.Context(), u.ID, in.ItemID)
	if err != nil {
		return err
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	return writeJSON(w, status, subscription)
}

func (s *Server) subscriptions(w http.ResponseWriter, r *http.Request, u store.User) error {
	state := r.URL.Query().Get("status")
	var v validator
	if state != "" {
		v.oneOf("status", state, "active", "history")
	}
	if err := v.err(); err != nil {
		return err
	}
	list, err := s.store.Subscriptions(r.Context(), u.ID, state)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, list)
}

func (s *Server) cancel(w http.ResponseWriter, r *http.Request, u store.User) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	if err := s.store.Cancel(r.Context(), u.ID, id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) notifications(w http.ResponseWriter, r *http.Request, u store.User) error {
	list, err := s.store.Notifications(r.Context(), u.ID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, list)
}
