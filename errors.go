package secretcarousel

import "fmt"

// SecretCarouselError is the base error type for all API failures.
type SecretCarouselError struct {
	Message    string
	StatusCode int
	Body       []byte
}

func (e *SecretCarouselError) Error() string {
	return e.Message
}

// AuthenticationError represents a 401 response.
type AuthenticationError struct{ SecretCarouselError }

// ForbiddenError represents a 403 response.
type ForbiddenError struct{ SecretCarouselError }

// NotFoundError represents a 404 response.
type NotFoundError struct{ SecretCarouselError }

// ValidationError represents a 400 response.
type ValidationError struct{ SecretCarouselError }

// mapError creates a typed error from an HTTP status code and response body.
func mapError(statusCode int, body []byte, msg string) error {
	if msg == "" {
		msg = fmt.Sprintf("HTTP %d", statusCode)
	}
	base := SecretCarouselError{Message: msg, StatusCode: statusCode, Body: body}
	switch statusCode {
	case 401:
		return &AuthenticationError{base}
	case 403:
		return &ForbiddenError{base}
	case 404:
		return &NotFoundError{base}
	case 400:
		return &ValidationError{base}
	default:
		return &base
	}
}
