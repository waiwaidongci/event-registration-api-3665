package handler

import (
	"errors"
	"net/http"

	"github.com/example/event-registration-api/internal/service"
)

func statusForError(err error) (int, bool) {
	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		return http.StatusUnauthorized, true
	case errors.Is(err, service.ErrUsernameTaken):
		return http.StatusConflict, true
	case errors.Is(err, service.ErrEventNotFound):
		return http.StatusNotFound, true
	case errors.Is(err, service.ErrRegistrationNotFound):
		return http.StatusNotFound, true
	case errors.Is(err, service.ErrForbidden):
		return http.StatusForbidden, true
	case errors.Is(err, service.ErrEventFull):
		return http.StatusConflict, true
	case errors.Is(err, service.ErrRegistrationClosed):
		return http.StatusConflict, true
	case errors.Is(err, service.ErrAlreadyRegistered):
		return http.StatusConflict, true
	case errors.Is(err, service.ErrAlreadyCancelled):
		return http.StatusConflict, true
	case errors.Is(err, service.ErrInvalidAnswers):
		return http.StatusBadRequest, true
	case errors.Is(err, service.ErrEventAlreadyStarted):
		return http.StatusBadRequest, true
	case errors.Is(err, service.ErrInvalidEventWindow):
		return http.StatusBadRequest, true
	default:
		return http.StatusInternalServerError, false
	}
}
