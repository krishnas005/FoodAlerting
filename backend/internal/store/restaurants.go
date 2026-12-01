package store

import (
	"context"
	"strings"
	"time"

	"foodalert/internal/apperr"
)

type Restaurant struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Address     string    `json:"address" db:"address"`
	Cuisine     string    `json:"cuisine" db:"cuisine"`
	ImageURL    *string   `json:"image_url" db:"image_url"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

const restaurantColumns = `id, name, description, address, cuisine, image_url, created_at, updated_at`

func (s *Store) OwnedRestaurant(ctx context.Context, ownerID string) (Restaurant, error) {
	return one[Restaurant](ctx, s.DB, apperr.ErrNoRestaurant,
		`SELECT `+restaurantColumns+` FROM restaurants WHERE owner_id = $1`, ownerID)
}

func (s *Store) Restaurant(ctx context.Context, id string) (Restaurant, error) {
	return one[Restaurant](ctx, s.DB, apperr.ErrRestaurantNotFound,
		`SELECT `+restaurantColumns+` FROM restaurants WHERE id = $1`, id)
}

func (s *Store) CreateRestaurant(ctx context.Context, ownerID string, r Restaurant) (Restaurant, error) {
	created, err := one[Restaurant](ctx, s.DB, nil, `
		INSERT INTO restaurants (owner_id, name, description, address, cuisine, image_url)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+restaurantColumns,
		ownerID, r.Name, r.Description, r.Address, r.Cuisine, r.ImageURL)
	if violates(err, "restaurants_owner_id_key") {
		return Restaurant{}, apperr.ErrRestaurantExists
	}
	return created, err
}

func (s *Store) UpdateRestaurant(ctx context.Context, r Restaurant) (Restaurant, error) {
	return one[Restaurant](ctx, s.DB, apperr.ErrNoRestaurant, `
		UPDATE restaurants SET name = $2, description = $3, address = $4, cuisine = $5, image_url = $6, updated_at = now()
		WHERE id = $1 RETURNING `+restaurantColumns,
		r.ID, r.Name, r.Description, r.Address, r.Cuisine, r.ImageURL)
}

func (s *Store) SearchRestaurants(ctx context.Context, name string, limit, offset int) ([]Restaurant, error) {
	pattern := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(name)) + "%"
	return many[Restaurant](ctx, s.DB,
		`SELECT `+restaurantColumns+` FROM restaurants WHERE name ILIKE $1 ORDER BY name, id LIMIT $2 OFFSET $3`,
		pattern, limit, offset)
}
