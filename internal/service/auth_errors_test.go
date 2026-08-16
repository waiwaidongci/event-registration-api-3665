package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/example/event-registration-api/internal/model"
	"golang.org/x/crypto/bcrypt"
)

type fakeAuthUserRepository struct {
	user *model.User
	err  error
}

func (f *fakeAuthUserRepository) CreateUser(ctx context.Context, username, passwordHash, role string) (*model.User, error) {
	return nil, f.err
}

func (f *fakeAuthUserRepository) FindUserByUsername(ctx context.Context, username string) (*model.User, error) {
	return f.user, f.err
}

func TestAuthServiceLoginWrongPasswordReturnsKnownError(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	users := &fakeAuthUserRepository{user: &model.User{
		ID:           7,
		Username:     "alice",
		PasswordHash: string(hash),
		Role:         "user",
	}}
	service := NewAuthService(users, "secret", time.Hour)

	_, err = service.Login(context.Background(), "alice", "wrong-password")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}
