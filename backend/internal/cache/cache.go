package cache

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"foodalert/internal/store"

	"github.com/redis/go-redis/v9"
)

type Menus struct {
	client *redis.Client
	ttl    time.Duration
}

func New(url string, ttl time.Duration) *Menus {
	if url == "" {
		return nil
	}
	opts, err := redis.ParseURL(url)
	if err != nil {
		slog.Warn("invalid REDIS_URL; caching disabled", "error", err)
		return nil
	}
	opts.DialTimeout, opts.ReadTimeout, opts.WriteTimeout = 250*time.Millisecond, 250*time.Millisecond, 250*time.Millisecond
	opts.MaxRetries = -1
	return &Menus{client: redis.NewClient(opts), ttl: ttl}
}

func Key(restaurantID string) string { return "restaurant:" + restaurantID + ":menu" }

func (m *Menus) Get(ctx context.Context, restaurantID string) ([]store.MenuItem, bool) {
	if m == nil {
		return nil, false
	}
	data, err := m.client.Get(ctx, Key(restaurantID)).Bytes()
	var menu []store.MenuItem
	if err == nil {
		err = json.Unmarshal(data, &menu)
	}
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			slog.Warn("menu cache read failed", "error", err)
		}
		return nil, false
	}
	return menu, true
}

func (m *Menus) Set(ctx context.Context, restaurantID string, menu []store.MenuItem) {
	if m == nil {
		return
	}
	data, err := json.Marshal(menu)
	if err == nil {
		err = m.client.Set(ctx, Key(restaurantID), data, m.ttl).Err()
	}
	if err != nil {
		slog.Warn("menu cache write failed", "error", err)
	}
}

func (m *Menus) Invalidate(ctx context.Context, restaurantID string) {
	if m == nil {
		return
	}
	// already committed, so don't cancel with the request
	if err := m.client.Del(context.WithoutCancel(ctx), Key(restaurantID)).Err(); err != nil {
		slog.Warn("menu cache invalidation failed; the entry expires with its TTL", "error", err)
	}
}

func (m *Menus) Close() {
	if m != nil {
		_ = m.client.Close()
	}
}
