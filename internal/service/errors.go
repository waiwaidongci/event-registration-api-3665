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
	ErrEventAlreadyStarted  = errors.New("event has already started")
	ErrInvalidEventWindow   = errors.New("event start time must be before deadline")
)
