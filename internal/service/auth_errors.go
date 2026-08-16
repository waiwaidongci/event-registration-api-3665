package service

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

func NormalizePasswordError(err error) error {
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return ErrInvalidCredentials
	}
	return err
}

func IsAuthServiceError(err error) bool {
	return errors.Is(err, ErrInvalidCredentials) || errors.Is(err, ErrUsernameTaken)
}
