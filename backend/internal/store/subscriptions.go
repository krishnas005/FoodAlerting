package store

import (
	"context"
	"errors"
	"time"

	"foodalert/internal/apperr"

	"github.com/jackc/pgx/v5"
)

type Subscription struct {
	ID                 string     `json:"id" db:"id"`
	ItemID             string     `json:"item_id" db:"item_id"`
	ItemName           string     `json:"item_name" db:"item_name"`
	RestaurantID       string     `json:"restaurant_id" db:"restaurant_id"`
	RestaurantName     string     `json:"restaurant_name" db:"restaurant_name"`
	Status             string     `json:"status" db:"status"`
	CreatedAt          time.Time  `json:"created_at" db:"created_at"`
	CompletedAt        *time.Time `json:"completed_at" db:"completed_at"`
	CancellationReason *string    `json:"cancellation_reason" db:"cancellation_reason"`
}

const subscriptionSelect = `
	SELECT s.id, s.item_id, m.name AS item_name, r.id AS restaurant_id, r.name AS restaurant_name,
	       s.status, s.created_at, s.completed_at, s.cancellation_reason
	FROM subscriptions s
	JOIN menu_items m ON m.id = s.item_id
	JOIN restaurants r ON r.id = m.restaurant_id`

// The item lock serialises this with restocks; the unique index backs it up.
func (s *Store) Subscribe(ctx context.Context, userID, itemID string) (out Subscription, created bool, err error) {
	err = pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var available bool
		var version int
		err := tx.QueryRow(ctx,
			`SELECT is_available, version FROM menu_items WHERE id = $1 AND archived_at IS NULL FOR UPDATE`,
			itemID).Scan(&available, &version)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return apperr.ErrItemNotFound
		case err != nil:
			return err
		case available:
			return apperr.ErrItemAvailable
		}

		var id string
		err = tx.QueryRow(ctx, `SELECT id FROM subscriptions WHERE user_id = $1 AND item_id = $2 AND status = 'active'`,
			userID, itemID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			created = true
			err = tx.QueryRow(ctx,
				`INSERT INTO subscriptions (user_id, item_id, subscribed_version) VALUES ($1, $2, $3) RETURNING id`,
				userID, itemID, version).Scan(&id)
		}
		if err != nil {
			return err
		}
		out, err = one[Subscription](ctx, tx, apperr.ErrSubNotFound, subscriptionSelect+` WHERE s.id = $1`, id)
		return err
	})
	return out, created, err
}

func (s *Store) Subscriptions(ctx context.Context, userID, state string) ([]Subscription, error) {
	return many[Subscription](ctx, s.DB, subscriptionSelect+`
		WHERE s.user_id = $1 AND ($2 = '' OR ($2 = 'active') = (s.status = 'active'))
		ORDER BY s.created_at DESC`, userID, state)
}

func (s *Store) Cancel(ctx context.Context, userID, id string) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx, `SELECT status FROM subscriptions WHERE id = $1 AND user_id = $2 FOR UPDATE`,
			id, userID).Scan(&status)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return apperr.ErrSubNotFound
		case err != nil:
			return err
		case status == "notified":
			return apperr.ErrSubNotActive
		case status == "cancelled":
			return nil
		}
		_, err = tx.Exec(ctx, `UPDATE subscriptions SET status = 'cancelled', completed_at = now(),
			cancellation_reason = 'cancelled_by_customer' WHERE id = $1`, id)
		return err
	})
}

type Notification struct {
	ID             string     `json:"id" db:"id"`
	SubscriptionID string     `json:"subscription_id" db:"subscription_id"`
	ItemName       string     `json:"item_name" db:"item_name"`
	RestaurantName string     `json:"restaurant_name" db:"restaurant_name"`
	Status         string     `json:"status" db:"status"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	SentAt         *time.Time `json:"sent_at" db:"sent_at"`
}

func (s *Store) Notifications(ctx context.Context, userID string) ([]Notification, error) {
	return many[Notification](ctx, s.DB, `
		SELECT n.id, n.subscription_id, m.name AS item_name, r.name AS restaurant_name,
		       n.status, n.created_at, n.sent_at
		FROM notifications n
		JOIN subscriptions s ON s.id = n.subscription_id
		JOIN menu_items m ON m.id = s.item_id
		JOIN restaurants r ON r.id = m.restaurant_id
		WHERE s.user_id = $1
		ORDER BY n.created_at DESC`, userID)
}
