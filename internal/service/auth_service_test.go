package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"landing-page-pkl/internal/model"
	"landing-page-pkl/internal/repository"
)

type fakeUserStore struct {
	byUsername map[string]*model.User
	byID       map[int64]*model.User
	err        error
}

func (f *fakeUserStore) FindByUsername(_ context.Context, username string) (*model.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	user, ok := f.byUsername[username]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	return user, nil
}

func (f *fakeUserStore) FindByID(_ context.Context, id int64) (*model.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	user, ok := f.byID[id]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	return user, nil
}

func newFakeUserStore(user *model.User) *fakeUserStore {
	return &fakeUserStore{
		byUsername: map[string]*model.User{user.Username: user},
		byID:       map[int64]*model.User{user.ID: user},
	}
}

func newTestUser(t *testing.T, password string) *model.User {
	t.Helper()

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword error = %v", err)
	}
	return &model.User{
		ID:           1,
		Nama:         "Admin Kedai",
		Username:     "admin",
		PasswordHash: hash,
		Role:         model.RoleAdmin,
		Aktif:        true,
	}
}

func TestHashPasswordDanCheckPassword(t *testing.T) {
	hash, err := HashPassword("rahasia123")
	if err != nil {
		t.Fatalf("HashPassword error = %v", err)
	}
	if err := CheckPassword("rahasia123", hash); err != nil {
		t.Fatalf("CheckPassword benar error = %v", err)
	}
	if err := CheckPassword("salah", hash); err == nil {
		t.Fatal("CheckPassword salah = nil, want error")
	}
}

func TestLoginDanAuthenticate(t *testing.T) {
	user := newTestUser(t, "rahasia123")
	store := newFakeUserStore(user)
	svc := NewAuthService(store, "secret-test")

	got, token, err := svc.Login(context.Background(), "  admin  ", "rahasia123")
	if err != nil {
		t.Fatalf("Login error = %v", err)
	}
	if got == nil || got.ID != user.ID {
		t.Fatalf("Login user = %+v, want ID %d", got, user.ID)
	}
	if token == "" {
		t.Fatal("Login token kosong")
	}

	authUser, err := svc.Authenticate(context.Background(), token)
	if err != nil {
		t.Fatalf("Authenticate error = %v", err)
	}
	if authUser == nil || authUser.ID != user.ID {
		t.Fatalf("Authenticate user = %+v, want ID %d", authUser, user.ID)
	}
}

func TestLoginKredensialDitolak(t *testing.T) {
	user := newTestUser(t, "rahasia123")

	tests := []struct {
		name     string
		username string
		password string
	}{
		{name: "password salah", username: "admin", password: "salah"},
		{name: "user tidak ada", username: "tidak-ada", password: "rahasia123"},
		{name: "username kosong", username: "  ", password: "rahasia123"},
		{name: "password kosong", username: "admin", password: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewAuthService(newFakeUserStore(user), "secret-test")
			if _, _, err := svc.Login(context.Background(), tt.username, tt.password); !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("Login error = %v, want ErrInvalidCredentials", err)
			}
		})
	}
}

func TestLoginUserNonaktif(t *testing.T) {
	user := newTestUser(t, "rahasia123")
	user.Aktif = false
	svc := NewAuthService(newFakeUserStore(user), "secret-test")

	if _, _, err := svc.Login(context.Background(), "admin", "rahasia123"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login error = %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginDatabaseUnavailable(t *testing.T) {
	store := &fakeUserStore{err: repository.ErrDatabaseUnavailable}
	svc := NewAuthService(store, "secret-test")

	if _, _, err := svc.Login(context.Background(), "admin", "rahasia123"); !errors.Is(err, ErrAuthUnavailable) {
		t.Fatalf("Login error = %v, want ErrAuthUnavailable", err)
	}
}

func TestAuthenticateTokenTidakValid(t *testing.T) {
	user := newTestUser(t, "rahasia123")
	store := newFakeUserStore(user)
	svc := NewAuthService(store, "secret-test")

	_, token, err := svc.Login(context.Background(), "admin", "rahasia123")
	if err != nil {
		t.Fatalf("Login error = %v", err)
	}

	otherSvc := NewAuthService(store, "secret-lain")
	expiredSvc := NewAuthService(store, "secret-test")
	expiredSvc.ttl = -time.Minute
	_, expiredToken, err := expiredSvc.Login(context.Background(), "admin", "rahasia123")
	if err != nil {
		t.Fatalf("Login expired error = %v", err)
	}

	tests := []struct {
		name  string
		svc   *AuthService
		token string
	}{
		{name: "kosong", svc: svc, token: ""},
		{name: "bukan token", svc: svc, token: "bukan-token"},
		{name: "tamper", svc: svc, token: token + "x"},
		{name: "secret berbeda", svc: otherSvc, token: token},
		{name: "kedaluwarsa", svc: expiredSvc, token: expiredToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.svc.Authenticate(context.Background(), tt.token); !errors.Is(err, ErrInvalidSession) {
				t.Fatalf("Authenticate error = %v, want ErrInvalidSession", err)
			}
		})
	}
}

func TestAuthenticateUserNonaktif(t *testing.T) {
	user := newTestUser(t, "rahasia123")
	store := newFakeUserStore(user)
	svc := NewAuthService(store, "secret-test")

	_, token, err := svc.Login(context.Background(), "admin", "rahasia123")
	if err != nil {
		t.Fatalf("Login error = %v", err)
	}

	user.Aktif = false
	if _, err := svc.Authenticate(context.Background(), token); !errors.Is(err, ErrInvalidSession) {
		t.Fatalf("Authenticate error = %v, want ErrInvalidSession", err)
	}
}

func TestAuthenticateUserDihapus(t *testing.T) {
	user := newTestUser(t, "rahasia123")
	store := newFakeUserStore(user)
	svc := NewAuthService(store, "secret-test")

	_, token, err := svc.Login(context.Background(), "admin", "rahasia123")
	if err != nil {
		t.Fatalf("Login error = %v", err)
	}

	delete(store.byID, user.ID)
	if _, err := svc.Authenticate(context.Background(), token); !errors.Is(err, ErrInvalidSession) {
		t.Fatalf("Authenticate error = %v, want ErrInvalidSession", err)
	}
}

func TestAuthenticateDatabaseUnavailable(t *testing.T) {
	user := newTestUser(t, "rahasia123")
	store := newFakeUserStore(user)
	svc := NewAuthService(store, "secret-test")

	_, token, err := svc.Login(context.Background(), "admin", "rahasia123")
	if err != nil {
		t.Fatalf("Login error = %v", err)
	}

	store.err = repository.ErrDatabaseUnavailable
	if _, err := svc.Authenticate(context.Background(), token); !errors.Is(err, ErrAuthUnavailable) {
		t.Fatalf("Authenticate error = %v, want ErrAuthUnavailable", err)
	}
}
