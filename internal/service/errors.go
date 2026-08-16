package service

import "errors"

var (
	ErrInvalidCredentials   = errors.New("invalid username or password")
	ErrUsernameTaken        = errors.New("username already exists")
	ErrEventNotFound        = errors.New("event not found")
	ErrEventFull            = errors.New("event capacity is full")
	ErrRegistrationClosed   = errors.New("registration is closed")
	ErrAlreadyRegistered    = errors.New("already registered for this event")
	ErrRegistrationNotFound = errors.New("registration not found")
	ErrAlreadyCancelled     = errors.New("registration is already cancelled")
	ErrForbidden            = errors.New("forbidden")
	ErrInvalidAnswers       = errors.New("invalid answers")
)

func IsKnownServiceError(err error) bool {
	return errors.Is(err, ErrInvalidCredentials) ||
		errors.Is(err, ErrUsernameTaken) ||
		errors.Is(err, ErrEventNotFound) ||
		errors.Is(err, ErrEventFull) ||
		errors.Is(err, ErrRegistrationClosed) ||
		errors.Is(err, ErrAlreadyRegistered) ||
		errors.Is(err, ErrRegistrationNotFound) ||
		errors.Is(err, ErrAlreadyCancelled) ||
		errors.Is(err, ErrForbidden) ||
		errors.Is(err, ErrInvalidAnswers)
}
