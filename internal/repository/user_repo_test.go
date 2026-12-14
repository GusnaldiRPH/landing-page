package repository

import (
	"context"
	"errors"
	"testing"
)

func TestUserRepositoryTanpaDatabase(t *testing.T) {
	repo := NewUserRepository(nil)

	if _, err := repo.FindByUsername(context.Background(), "admin"); !errors.Is(err, ErrDatabaseUnavailable) {
		t.Fatalf("FindByUsername error = %v, want ErrDatabaseUnavailable", err)
	}
	if _, err := repo.FindByID(context.Background(), 1); !errors.Is(err, ErrDatabaseUnavailable) {
		t.Fatalf("FindByID error = %v, want ErrDatabaseUnavailable", err)
	}
}
