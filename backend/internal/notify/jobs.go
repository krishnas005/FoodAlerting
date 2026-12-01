package notify

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func HandleMessage(ctx context.Context, db *pgxpool.Pool, value []byte, appBaseURL string) (int, error) {
	var e RestockEvent
	if json.Unmarshal(value, &e) != nil || !uuidPattern.MatchString(e.EventID) || !uuidPattern.MatchString(e.ItemID) {
		slog.Error("discarding malformed restock event")
		return 0, nil
	}
	created := 0
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var item, restaurant, restaurantID string
		var price int64
		// skip stale events
		err := tx.QueryRow(ctx, `
			SELECT m.name, m.price_paise, r.name, r.id
			FROM menu_items m
			JOIN restaurants r ON r.id = m.restaurant_id
			JOIN outbox_events o ON o.id = $1 AND o.item_id = m.id
			WHERE m.id = $2 AND m.archived_at IS NULL AND m.is_available AND m.version = $3
			FOR UPDATE OF m`, e.EventID, e.ItemID, e.ItemVersion).Scan(&item, &price, &restaurant, &restaurantID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}

		rows, err := tx.Query(ctx, `
			SELECT s.id, u.email, u.name FROM subscriptions s JOIN users u ON u.id = s.user_id
			WHERE s.item_id = $1 AND s.status = 'active' AND s.subscribed_version < $2`, e.ItemID, e.ItemVersion)
		if err != nil {
			return err
		}
		type recipient struct{ SubscriptionID, Email, Name string }
		recipients, err := pgx.CollectRows(rows, pgx.RowToStructByPos[recipient])
		if err != nil {
			return err
		}
		menuURL := appBaseURL + "/restaurants/" + restaurantID
		for _, r := range recipients {
			tag, err := tx.Exec(ctx, `
				INSERT INTO notifications (subscription_id, event_id, item_version, email_payload)
				VALUES ($1, $2, $3, $4) ON CONFLICT (subscription_id, event_id) DO NOTHING`,
				r.SubscriptionID, e.EventID, e.ItemVersion,
				RestockEmail(r.Email, r.Name, item, restaurant, price, menuURL))
			if err != nil {
				return err
			}
			created += int(tag.RowsAffected())
		}
		return nil
	})
	return created, err
}
