package api

import (
	"encoding/json"
	"fmt"
	"net/mail"
	"net/url"
	"strings"
	"unicode/utf8"

	"foodalert/internal/apperr"
)

// field distinguishes a missing key from an explicit null (needed for PATCH).
type field[T any] struct {
	Set   bool
	Value *T
}

func (f *field[T]) UnmarshalJSON(data []byte) error {
	f.Set = true
	return json.Unmarshal(data, &f.Value)
}

type validator []string

func (v *validator) fail(name, message string) { *v = append(*v, name+": "+message) }

func (v validator) err() error {
	if len(v) == 0 {
		return nil
	}
	return apperr.Invalid(strings.Join(v, "; "))
}

func (v *validator) text(name, value string, min, max int) string {
	value = strings.TrimSpace(value)
	if n := utf8.RuneCountInString(value); n < min || n > max {
		v.fail(name, fmt.Sprintf("must be %d to %d characters", min, max))
	}
	return value
}

func (v *validator) patch(name string, f field[string], dst *string, min, max int) {
	switch {
	case !f.Set:
	case f.Value == nil:
		v.fail(name, "cannot be null")
	default:
		*dst = v.text(name, *f.Value, min, max)
	}
}

func (v *validator) imageURL(value *string) *string {
	if value != nil {
		u, err := url.Parse(*value)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(*value) > 2048 {
			v.fail("image_url", "must be an http or https URL")
		}
	}
	return value
}

func (v *validator) oneOf(name, value string, allowed ...string) {
	for _, a := range allowed {
		if value == a {
			return
		}
	}
	v.fail(name, "must be one of "+strings.Join(allowed, ", "))
}

func (v *validator) email(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	address, err := mail.ParseAddress(value)
	_, domain, _ := strings.Cut(value, "@")
	if err != nil || address.Address != value || !strings.Contains(domain, ".") || len(value) > 320 {
		v.fail("email", "must be a valid email address")
	}
	return value
}
