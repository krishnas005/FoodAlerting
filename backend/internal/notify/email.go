package notify

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Email struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
	HTML    string `json:"html"`
}

type Sender interface {
	Send(ctx context.Context, email Email, idempotencyKey string) (string, error)
}

// RejectedError: refused for good, don't retry.
type RejectedError struct{ Reason string }

func (e *RejectedError) Error() string { return "rejected: " + e.Reason }

// RateLimitedError: not accepted, safe to retry.
type RateLimitedError struct{ RetryAfter time.Duration }

func (e *RateLimitedError) Error() string { return "rate limited by the email provider" }

// ErrUnknownOutcome: it may have been sent.
var ErrUnknownOutcome = errors.New("delivery outcome unknown")

func FormatPrice(paise int64) string {
	if paise%100 == 0 {
		return fmt.Sprintf("₹%d", paise/100)
	}
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

func RestockEmail(to, customer, item, restaurant string, pricePaise int64, menuURL string) Email {
	greeting := "Hi " + customer + ","
	news := fmt.Sprintf("%s from %s is available again for %s.", item, restaurant, FormatPrice(pricePaise))
	visit := "Visit the restaurant menu to check its current availability."
	reason := "You received this email because you subscribed to an availability alert for this food item."
	notice := "Availability is subject to change. This notification does not reserve the food item."

	text := []string{greeting, news, visit}
	body := []string{html.EscapeString(greeting), html.EscapeString(news), visit}
	// no point linking to localhost
	if !isLocal(menuURL) {
		text = append(text, menuURL)
		body = append(body, `<a href="`+html.EscapeString(menuURL)+`">View the menu</a>`)
	}
	text = append(text, reason, notice)
	body = append(body, reason, notice)
	return Email{
		To:      to,
		Subject: "Your favourite dish is back!",
		Text:    strings.Join(text, "\n\n"),
		HTML:    "<p>" + strings.Join(body, "</p><p>") + "</p>",
	}
}

func isLocal(link string) bool {
	u, err := url.Parse(link)
	if err != nil {
		return true
	}
	host := u.Hostname()
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

type MockSender struct {
	mu   sync.Mutex
	Sent map[string]Email
}

func (m *MockSender) Send(_ context.Context, email Email, key string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Sent == nil {
		m.Sent = map[string]Email{}
	}
	if _, ok := m.Sent[key]; !ok {
		m.Sent[key] = email
		slog.Info("mock email accepted", "key", key)
	}
	return "mock-" + key, nil
}
