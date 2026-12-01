package api

import (
	"net/http"
	"strconv"
	"strings"

	"foodalert/internal/apperr"
	"foodalert/internal/store"
)

const maxPricePaise = 10_000_000 // ₹1,00,000

type itemInput struct {
	Name        field[string] `json:"name"`
	Description field[string] `json:"description"`
	Category    field[string] `json:"category"`
	FoodType    field[string] `json:"food_type"`
	PricePaise  field[int64]  `json:"price_paise"`
	ImageURL    field[string] `json:"image_url"`
}

func (in itemInput) validate(v *validator, item *store.MenuItem) {
	v.patch("name", in.Name, &item.Name, 1, 120)
	v.patch("description", in.Description, &item.Description, 0, 1000)
	v.patch("category", in.Category, &item.Category, 1, 60)
	v.patch("food_type", in.FoodType, &item.FoodType, 1, 10)
	if in.FoodType.Set && in.FoodType.Value != nil {
		v.oneOf("food_type", item.FoodType, "veg", "non_veg")
	}
	if in.PricePaise.Set {
		if p := in.PricePaise.Value; p == nil || *p < 0 || *p > maxPricePaise {
			v.fail("price_paise", "must be a whole number from 0 to 10000000")
		} else {
			item.PricePaise = *p
		}
	}
	if in.ImageURL.Set {
		item.ImageURL = v.imageURL(in.ImageURL.Value)
	}
}

func (s *Server) owned(r *http.Request, u store.User) (string, error) {
	restaurant, err := s.store.OwnedRestaurant(r.Context(), u.ID)
	return restaurant.ID, err
}

func (s *Server) ownedItem(r *http.Request, u store.User) (restaurantID, itemID string, err error) {
	if itemID, err = pathID(r); err == nil {
		restaurantID, err = s.owned(r, u)
	}
	return restaurantID, itemID, err
}

func (s *Server) ownedMenu(w http.ResponseWriter, r *http.Request, u store.User) error {
	var available *bool
	if raw := r.URL.Query().Get("available"); raw != "" {
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return apperr.Invalid("available: must be true or false")
		}
		available = &b
	}
	restaurantID, err := s.owned(r, u)
	if err != nil {
		return err
	}
	menu, err := s.store.Menu(r.Context(), restaurantID, strings.TrimSpace(r.URL.Query().Get("category")), available)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, menu)
}

func (s *Server) createItem(w http.ResponseWriter, r *http.Request, u store.User) error {
	var in struct {
		itemInput
		IsAvailable *bool `json:"is_available"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	var v validator
	required := map[string]bool{"name": in.Name.Set, "category": in.Category.Set, "food_type": in.FoodType.Set,
		"price_paise": in.PricePaise.Set}
	for name, set := range required {
		if !set {
			v.fail(name, "is required")
		}
	}
	item := store.MenuItem{IsAvailable: in.IsAvailable == nil || *in.IsAvailable}
	in.validate(&v, &item)
	if err := v.err(); err != nil {
		return err
	}
	restaurantID, err := s.owned(r, u)
	if err != nil {
		return err
	}
	item.RestaurantID = restaurantID
	created, err := s.store.CreateItem(r.Context(), item)
	if err != nil {
		return err
	}
	s.menus.Invalidate(r.Context(), restaurantID)
	return writeJSON(w, http.StatusCreated, created)
}

func (s *Server) editItem(w http.ResponseWriter, r *http.Request, u store.User) error {
	var in itemInput
	if err := decode(w, r, &in); err != nil {
		return err
	}
	var v validator
	in.validate(&v, &store.MenuItem{})
	if err := v.err(); err != nil {
		return err
	}
	restaurantID, itemID, err := s.ownedItem(r, u)
	if err != nil {
		return err
	}
	item, err := s.store.EditItem(r.Context(), restaurantID, itemID, func(i *store.MenuItem) { in.validate(&v, i) })
	if err != nil {
		return err
	}
	s.menus.Invalidate(r.Context(), restaurantID)
	return writeJSON(w, http.StatusOK, item)
}

func (s *Server) archiveItem(w http.ResponseWriter, r *http.Request, u store.User) error {
	restaurantID, itemID, err := s.ownedItem(r, u)
	if err != nil {
		return err
	}
	if err := s.store.ArchiveItem(r.Context(), restaurantID, itemID); err != nil {
		return err
	}
	s.menus.Invalidate(r.Context(), restaurantID)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) setAvailability(w http.ResponseWriter, r *http.Request, u store.User) error {
	var in struct {
		Available *bool `json:"available"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	var v validator
	if in.Available == nil {
		v.fail("available", "is required")
		return v.err()
	}
	restaurantID, itemID, err := s.ownedItem(r, u)
	if err != nil {
		return err
	}
	item, changed, err := s.store.SetAvailability(r.Context(), restaurantID, itemID, *in.Available)
	if err != nil {
		return err
	}
	if changed {
		s.menus.Invalidate(r.Context(), restaurantID)
	}
	return writeJSON(w, http.StatusOK, map[string]any{"item": item, "changed": changed})
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request, u store.User) error {
	restaurantID, err := s.owned(r, u)
	if err != nil {
		return err
	}
	dashboard, err := s.store.Dashboard(r.Context(), restaurantID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, dashboard)
}

func (s *Server) demand(w http.ResponseWriter, r *http.Request, u store.User) error {
	restaurantID, err := s.owned(r, u)
	if err != nil {
		return err
	}
	rows, err := s.store.Demand(r.Context(), restaurantID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, rows)
}
