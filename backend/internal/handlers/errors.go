package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/premveer/whatsapp-mini/internal/services"
)

// AppError represents a structured API error
type AppError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Status  int    `json:"status"`
}

// Error satisfies the stdlib error interface
func (e AppError) Error() string {
	return e.Message
}

// mapToAppError converts service errors to AppError
func mapToAppError(err error) AppError {
	switch err {
	case services.ErrNoConversationID:
		return AppError{
			Code:    "INVALID_ARGUMENT",
			Message: "conversationId is required",
			Status:  http.StatusBadRequest,
		}
	// Add other cases here, e.g.:
	// case services.ErrInvalidInput:
	//     return AppError{Code: "INVALID_ARGUMENT", Message: "Invalid input", Status: http.StatusBadRequest}
	default:
		return AppError{
			Code:    "INTERNAL_ERROR",
			Message: "internal server error",
			Status:  http.StatusInternalServerError,
		}
	}
}

// RespondWithError handles the error response generation
func RespondWithError(w http.ResponseWriter, err error) {
	appErr, ok := err.(AppError)
	if !ok {
		appErr = mapToAppError(err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(appErr.Status)
	if encodeErr := json.NewEncoder(w).Encode(appErr); encodeErr != nil {
		// Fallback if encoding fails
		http.Error(w, `{"code":"INTERNAL_ERROR","message":"internal server error"}`, http.StatusInternalServerError)
	}
}

// RespondWithJSON handles the success response generation
func RespondWithJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if encodeErr := json.NewEncoder(w).Encode(payload); encodeErr != nil {
		http.Error(w, `{"code":"INTERNAL_ERROR","message":"internal server error"}`, http.StatusInternalServerError)
	}
}
