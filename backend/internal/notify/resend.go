package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

type Resend struct {
	APIKey string
	From   string
	URL    string
	Client *http.Client
}

func NewResend(apiKey, from string) *Resend {
	return &Resend{APIKey: apiKey, From: from, URL: "https://api.resend.com/emails",
		Client: &http.Client{Timeout: 10 * time.Second}}
}

func (s *Resend) Send(ctx context.Context, email Email, key string) (string, error) {
	body, err := json.Marshal(map[string]any{"from": s.From, "to": []string{email.To},
		"subject": email.Subject, "text": email.Text, "html": email.HTML})
	if err != nil {
		return "", &RejectedError{err.Error()}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.URL, bytes.NewReader(body))
	if err != nil {
		return "", &RejectedError{err.Error()}
	}
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)

	res, err := s.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnknownOutcome, err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 4096))

	status := res.StatusCode
	switch {
	case status == http.StatusTooManyRequests:
		seconds, _ := strconv.Atoi(res.Header.Get("Retry-After"))
		return "", &RateLimitedError{time.Duration(seconds) * time.Second}
	// 408/409 don't prove the email was refused
	case status >= 400 && status < 500 && status != 408 && status != 409:
		return "", &RejectedError{fmt.Sprintf("%d %s", status, data)}
	case status < 200 || status >= 300:
		return "", fmt.Errorf("%w: status %d", ErrUnknownOutcome, status)
	}
	var out struct{ ID string }
	if err := json.Unmarshal(data, &out); err != nil || out.ID == "" {
		return "", fmt.Errorf("%w: unreadable response", ErrUnknownOutcome)
	}
	return out.ID, nil
}
