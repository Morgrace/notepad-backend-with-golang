package utils

import (
	"errors"
	"net/http"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrBadRequest        = errors.New("bad request")
	ErrInternalServer    = errors.New("internal server error")
	ErrValidation        = errors.New("validation error")
	ErrDuplicateResource = errors.New("resource already exists")
)

// APIError represents a structured API error
type APIError struct {
	StatusCode int    `json:"-"`
	Code       string `json:"code"`
	Message    string `json:"message"`
	Details    string `json:"details,omitempty"`
}

func (e *APIError) Error() string {
	return e.Message
}

func NewAPIError(statusCode int, code, message, details string) *APIError {
	return &APIError{
		StatusCode: statusCode,
		Code:       code,
		Message:    message,
		Details:    details,
	}
}

func ErrNotFoundAPI(resource string) *APIError {
	return NewAPIError(http.StatusNotFound, "NOT_FOUND", resource+" not found", "")
}

func ErrUnauthorizedAPI(message string) *APIError {
	return NewAPIError(http.StatusUnauthorized, "UNAUTHORIZED", message, "")
}
func ErrBadRequestAPI(message string) *APIError {
	return NewAPIError(http.StatusBadRequest, "BAD_REQUEST", message, "")
}

func ErrValidationAPI(details string) *APIError {
	return NewAPIError(http.StatusBadRequest, "VALIDATION_ERROR", "Validation failed", details)
}

func ErrInternalServerAPI(message string) *APIError {
	return NewAPIError(http.StatusInternalServerError, "INTERNAL_ERROR", message, "")
}

func HandleError(w http.ResponseWriter, err error) {
	if apiErr, ok := err.(*APIError); ok {
		JSON(w, apiErr.StatusCode, Response{
			Success: false,
			Error:   apiErr.Message,
			Data: map[string]string{
				"code":    apiErr.Code,
				"details": apiErr.Details,
			},
		})
		return
	}
	// Default to internal server error
	Error(w, http.StatusInternalServerError, "An unexpected error occurred")
}
