package api

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"foodalert/internal/store"
)

func intParam(v *validator, r *http.Request, name string, fallback, min, max int) int {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < min || n > max {
		v.fail(name, "is out of range")
	}
	return n
}

func (s *Server) listRestaurants(w http.ResponseWriter, r *http.Request) error {
	var v validator
	search := r.URL.Query().Get("search")
	if utf8.RuneCountInString(search) > 100 {
		v.fail("search", "must be at most 100 characters")
	}
	limit := intParam(&v, r, "limit", 50, 1, 100)
	offset := intParam(&v, r, "offset", 0, 0, 1_000_000)
	if err := v.err(); err != nil {
		return err
	}
	list, err := s.store.SearchRestaurants(r.Context(), search, limit, offset)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, list)
}

func (s *Server) getRestaurant(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	restaurant, err := s.store.Restaurant(r.Context(), id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, restaurant)
}

// Cache the whole menu under one key and filter here, so invalidation is one delete.
func (s *Server) publicMenu(w http.ResponseWriter, r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	ctx := r.Context()
	menu, hit := s.menus.Get(ctx, id)
	if !hit {
		if _, err := s.store.Restaurant(ctx, id); err != nil {
			return err
		}
		if menu, err = s.store.Menu(ctx, id, "", nil); err != nil {
			return err
		}
		s.menus.Set(ctx, id, menu)
	}
	if category := strings.TrimSpace(r.URL.Query().Get("category")); category != "" {
		filtered := []store.MenuItem{}
		for _, item := range menu {
			if strings.EqualFold(item.Category, category) {
				filtered = append(filtered, item)
			}
		}
		menu = filtered
	}
	w.Header().Set("X-Cache", map[bool]string{true: "HIT", false: "MISS"}[hit])
	return writeJSON(w, http.StatusOK, menu)
}

type restaurantInput struct {
	Name        field[string] `json:"name"`
	Description field[string] `json:"description"`
	Address     field[string] `json:"address"`
	Cuisine     field[string] `json:"cuisine"`
	ImageURL    field[string] `json:"image_url"`
}

func (in restaurantInput) apply(v *validator, r *store.Restaurant) {
	v.patch("name", in.Name, &r.Name, 1, 120)
	v.patch("description", in.Description, &r.Description, 0, 1000)
	v.patch("address", in.Address, &r.Address, 1, 300)
	v.patch("cuisine", in.Cuisine, &r.Cuisine, 1, 80)
	if in.ImageURL.Set {
		r.ImageURL = v.imageURL(in.ImageURL.Value)
	}
}

func (s *Server) ownedRestaurant(w http.ResponseWriter, r *http.Request, u store.User) error {
	restaurant, err := s.store.OwnedRestaurant(r.Context(), u.ID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, restaurant)
}

func (s *Server) createRestaurant(w http.ResponseWriter, r *http.Request, u store.User) error {
	var in restaurantInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	var v validator
	var restaurant store.Restaurant
	for name, f := range map[string]field[string]{"name": in.Name, "address": in.Address, "cuisine": in.Cuisine} {
		if !f.Set {
			v.fail(name, "is required")
		}
	}
	in.apply(&v, &restaurant)
	if err := v.err(); err != nil {
		return err
	}
	created, err := s.store.CreateRestaurant(r.Context(), u.ID, restaurant)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, created)
}

func (s *Server) updateRestaurant(w http.ResponseWriter, r *http.Request, u store.User) error {
	var in restaurantInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	restaurant, err := s.store.OwnedRestaurant(r.Context(), u.ID)
	if err != nil {
		return err
	}
	var v validator
	in.apply(&v, &restaurant)
	if err := v.err(); err != nil {
		return err
	}
	updated, err := s.store.UpdateRestaurant(r.Context(), restaurant)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, updated)
}
