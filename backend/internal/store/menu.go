package store

import (
	"context"
	"time"

	"foodalert/internal/apperr"

	"github.com/jackc/pgx/v5"
)

type MenuItem struct {
	ID           string    `json:"id" db:"id"`
	RestaurantID string    `json:"restaurant_id" db:"restaurant_id"`
	Name         string    `json:"name" db:"name"`
	Description  string    `json:"description" db:"description"`
	Category     string    `json:"category" db:"category"`
	FoodType     string    `json:"food_type" db:"food_type"`
	PricePaise   int64     `json:"price_paise" db:"price_paise"`
	ImageURL     *string   `json:"image_url" db:"image_url"`
	IsAvailable  bool      `json:"is_available" db:"is_available"`
	Version      int       `json:"version" db:"version"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

const itemColumns = `id, restaurant_id, name, description, category, food_type, price_paise, image_url,
	is_available, version, updated_at`

func (s *Store) Menu(ctx context.Context, restaurantID, category string, available *bool) ([]MenuItem, error) {
	return many[MenuItem](ctx, s.DB, `
		SELECT `+itemColumns+` FROM menu_items
		WHERE restaurant_id = $1 AND archived_at IS NULL
		  AND ($2 = '' OR lower(category) = lower($2))
		  AND ($3::boolean IS NULL OR is_available = $3)
		ORDER BY category, name, id`, restaurantID, category, available)
}

func (s *Store) CreateItem(ctx context.Context, i MenuItem) (MenuItem, error) {
	return one[MenuItem](ctx, s.DB, nil, `
		INSERT INTO menu_items (restaurant_id, name, description, category, food_type, price_paise, image_url, is_available)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING `+itemColumns,
		i.RestaurantID, i.Name, i.Description, i.Category, i.FoodType, i.PricePaise, i.ImageURL, i.IsAvailable)
}

// Row lock so stock changes and new subscriptions can't interleave.
func (s *Store) withItem(ctx context.Context, restaurantID, itemID string, change func(pgx.Tx, MenuItem) error) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		item, err := one[MenuItem](ctx, tx, apperr.ErrItemNotFound, `
			SELECT `+itemColumns+` FROM menu_items
			WHERE id = $1 AND restaurant_id = $2 AND archived_at IS NULL FOR UPDATE`, itemID, restaurantID)
		if err != nil {
			return err
		}
		return change(tx, item)
	})
}

func (s *Store) EditItem(ctx context.Context, restaurantID, itemID string, apply func(*MenuItem)) (out MenuItem, err error) {
	err = s.withItem(ctx, restaurantID, itemID, func(tx pgx.Tx, i MenuItem) error {
		apply(&i)
		out, err = one[MenuItem](ctx, tx, apperr.ErrItemNotFound, `
			UPDATE menu_items SET name = $2, description = $3, category = $4, food_type = $5,
				price_paise = $6, image_url = $7, updated_at = now()
			WHERE id = $1 RETURNING `+itemColumns,
			i.ID, i.Name, i.Description, i.Category, i.FoodType, i.PricePaise, i.ImageURL)
		return err
	})
	return out, err
}

// The outbox row is written in the same transaction as the restock.
func (s *Store) SetAvailability(ctx context.Context, restaurantID, itemID string, available bool) (out MenuItem, changed bool, err error) {
	err = s.withItem(ctx, restaurantID, itemID, func(tx pgx.Tx, i MenuItem) error {
		if i.IsAvailable == available {
			out = i
			return nil
		}
		changed = true
		out, err = one[MenuItem](ctx, tx, apperr.ErrItemNotFound, `
			UPDATE menu_items SET is_available = $2, version = version + 1, updated_at = now()
			WHERE id = $1 RETURNING `+itemColumns, i.ID, available)
		if err != nil || !available {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO outbox_events (item_id, item_version) VALUES ($1, $2)`, out.ID, out.Version)
		return err
	})
	return out, changed, err
}

func (s *Store) ArchiveItem(ctx context.Context, restaurantID, itemID string) error {
	return s.withItem(ctx, restaurantID, itemID, func(tx pgx.Tx, i MenuItem) error {
		if _, err := tx.Exec(ctx, `UPDATE menu_items SET archived_at = now(), version = version + 1 WHERE id = $1`, i.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			WITH cancelled AS (
				UPDATE subscriptions SET status = 'cancelled', completed_at = now(), cancellation_reason = 'item_archived'
				WHERE item_id = $1 AND status = 'active' RETURNING id
			)
			UPDATE notifications SET status = 'skipped', last_error = 'item archived'
			WHERE status = 'pending' AND subscription_id IN (SELECT id FROM cancelled)`, i.ID)
		return err
	})
}

type Dashboard struct {
	Total         int `json:"total_items" db:"total_items"`
	Available     int `json:"available_items" db:"available_items"`
	OutOfStock    int `json:"out_of_stock_items" db:"out_of_stock_items"`
	Subscriptions int `json:"active_subscriptions" db:"active_subscriptions"`
}

func (s *Store) Dashboard(ctx context.Context, restaurantID string) (Dashboard, error) {
	return one[Dashboard](ctx, s.DB, nil, `
		SELECT count(*) AS total_items,
		       count(*) FILTER (WHERE is_available) AS available_items,
		       count(*) FILTER (WHERE NOT is_available) AS out_of_stock_items,
		       (SELECT count(*) FROM subscriptions s JOIN menu_items m ON m.id = s.item_id
		        WHERE m.restaurant_id = $1 AND m.archived_at IS NULL AND NOT m.is_available
		          AND s.status = 'active') AS active_subscriptions
		FROM menu_items WHERE restaurant_id = $1 AND archived_at IS NULL`, restaurantID)
}

type DemandRow struct {
	ItemID   string `json:"item_id" db:"item_id"`
	Name     string `json:"name" db:"name"`
	Category string `json:"category" db:"category"`
	Waiting  int    `json:"waiting_customers" db:"waiting_customers"`
}

func (s *Store) Demand(ctx context.Context, restaurantID string) ([]DemandRow, error) {
	return many[DemandRow](ctx, s.DB, `
		SELECT m.id AS item_id, m.name, m.category, count(s.id) AS waiting_customers
		FROM menu_items m JOIN subscriptions s ON s.item_id = m.id AND s.status = 'active'
		WHERE m.restaurant_id = $1 AND m.archived_at IS NULL AND NOT m.is_available
		GROUP BY m.id
		ORDER BY waiting_customers DESC, m.name`, restaurantID)
}
