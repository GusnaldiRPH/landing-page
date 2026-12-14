package repository

import (
	"context"
	"errors"
	"testing"

	"landing-page-pkl/internal/model"
)

func TestUserRepositoryTanpaDatabase(t *testing.T) {
	repo := NewUserRepository(nil)

	if _, err := repo.ListActive(context.Background()); !errors.Is(err, ErrDatabaseUnavailable) {
		t.Fatalf("ListActive error = %v, want ErrDatabaseUnavailable", err)
	}
	if _, err := repo.FindByID(context.Background(), 1); !errors.Is(err, ErrDatabaseUnavailable) {
		t.Fatalf("FindByID error = %v, want ErrDatabaseUnavailable", err)
	}
}

func TestDemoUserRepository(t *testing.T) {
	repo := NewDemoUserRepository()
	ctx := context.Background()

	users, err := repo.ListActive(ctx)
	if err != nil {
		t.Fatalf("ListActive error = %v", err)
	}
	if len(users) != 4 {
		t.Fatalf("len(users) = %d, want 4", len(users))
	}

	user, err := repo.FindByID(ctx, 2)
	if err != nil {
		t.Fatalf("FindByID error = %v", err)
	}
	if user.Role != model.RoleKasir {
		t.Errorf("FindByID(2).Role = %q, want kasir", user.Role)
	}

	if _, err := repo.FindByID(ctx, 99); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("FindByID(99) error = %v, want ErrUserNotFound", err)
	}
}
