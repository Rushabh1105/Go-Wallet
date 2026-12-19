package errors

import "net/http"

type AppError struct {
	StatusCode int    `json:"-"` // Dont expose this code to client
	Code       string `json:"code"`
	Message    string `json:"message"`
}

func (err *AppError) Error() string {
	return err.Message
}

func NewAppError(status int, code string, msg string) *AppError {
	return &AppError{
		StatusCode: status,
		Code:       code,
		Message:    msg,
	}
}

// Define the error standards that mostly use
var (
	ErrInternalServer  = NewAppError(http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "Something went wrong. please try again ...")
	ErrNotFound        = NewAppError(http.StatusNotFound, "NOT_FOUND", "Resource not found")
	ErrBadRequest      = NewAppError(http.StatusBadRequest, "BAD_REQUEST", "Invalid request")
	ErrUnauthorized    = NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	ErrForbidden       = NewAppError(http.StatusForbidden, "FORBIDDEN", "Forbidden")
	ErrTooManyRequests = NewAppError(http.StatusTooManyRequests, "TOO_MANY_REQUESTS", "Too many requests")
)
