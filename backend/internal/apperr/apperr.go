package apperr

import "net/http"

type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func Invalid(message string) *Error {
	return New(http.StatusUnprocessableEntity, "validation_error", message)
}

func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, "not_authenticated", message)
}

var (
	ErrCredentials        = New(401, "invalid_credentials", "Invalid email or password.")
	ErrForbidden          = New(403, "forbidden", "You do not have access to this resource.")
	ErrRestaurantNotFound = New(404, "restaurant_not_found", "Restaurant not found.")
	ErrNoRestaurant       = New(404, "restaurant_not_found", "You have not created a restaurant yet.")
	ErrItemNotFound       = New(404, "item_not_found", "Menu item not found.")
	ErrSubNotFound        = New(404, "subscription_not_found", "Subscription not found.")
	ErrEmailTaken         = New(409, "email_taken", "This email is already registered.")
	ErrRestaurantExists   = New(409, "restaurant_exists", "You already have a restaurant.")
	ErrItemAvailable      = New(409, "item_available", "This item is currently available.")
	ErrSubNotActive       = New(409, "subscription_not_active", "This subscription has already been completed.")
)
