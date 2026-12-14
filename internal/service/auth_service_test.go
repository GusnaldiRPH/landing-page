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
	users []*model.User
	byID  map[int64]*model.User
	err   error
}

func (f *fakeUserStore) ListActive(_ context.Context) ([]*model.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	active := make([]*model.User, 0, len(f.users))
	for _, user := range f.users {
		if user.Aktif {
			active = append(active, user)
		}
	}
	return active, nil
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

func newFakeUserStore(users ...*model.User) *fakeUserStore {
	store := &fakeUserStore{users: users, byID: map[int64]*model.User{}}
	for _, user := range users {
		store.byID[user.ID] = user
	}
	return store
}

func newTestUser(t *testing.T, pin string) *model.User {
	t.Helper()

	hash, err := HashPIN(pin)
	if err != nil {
		t.Fatalf("HashPIN error = %v", err)
	}
	return &model.User{
		ID:       1,
		Nama:     "Naya",
		Username: "naya",
		PinHash:  hash,
		Role:     model.RoleKasir,
		Aktif:    true,
	}
}

func TestHashPINDanCheckPIN(t *testing.T) {
	hash, err := HashPIN("222222")
	if err != nil {
		t.Fatalf("HashPIN error = %v", err)
	}
	if err := CheckPIN("222222", hash); err != nil {
		t.Fatalf("CheckPIN benar error = %v", err)
	}
	if err := CheckPIN("000000", hash); err == nil {
		t.Fatal("CheckPIN salah = nil, want error")
	}
}

func TestLoginByPINDanAuthenticate(t *testing.T) {
	user := newTestUser(t, "222222")
	svc := NewAuthService(newFakeUserStore(user), "secret-test")

	got, token, err := svc.LoginByPIN(context.Background(), " 222222 ")
	if err != nil {
		t.Fatalf("LoginByPIN error = %v", err)
	}
	if got == nil || got.ID != user.ID {
		t.Fatalf("LoginByPIN user = %+v, want ID %d", got, user.ID)
	}
	if token == "" {
		t.Fatal("LoginByPIN token kosong")
	}

	authUser, err := svc.Authenticate(context.Background(), token)
	if err != nil {
		t.Fatalf("Authenticate error = %v", err)
	}
	if authUser == nil || authUser.ID != user.ID {
		t.Fatalf("Authenticate user = %+v, want ID %d", authUser, user.ID)
	}
}

func TestLoginByPINMenemukanUserYangCocok(t *testing.T) {
	admin := &model.User{ID: 1, Nama: "Admin", Username: "admin", Role: model.RoleAdmin, Aktif: true}
	kasir := newTestUser(t, "222222")
	admin.PinHash, _ = HashPIN("111111")
	svc := NewAuthService(newFakeUserStore(admin, kasir), "secret-test")

	got, _, err := svc.LoginByPIN(context.Background(), "222222")
	if err != nil {
		t.Fatalf("LoginByPIN error = %v", err)
	}
	if got.ID != kasir.ID {
		t.Fatalf("LoginByPIN user ID = %d, want %d", got.ID, kasir.ID)
	}
}

func TestLoginByPINDitolak(t *testing.T) {
	user := newTestUser(t, "222222")

	tests := []struct {
		name string
		pin  string
	}{
		{name: "PIN salah", pin: "000000"},
		{name: "terlalu pendek", pin: "22222"},
		{name: "terlalu panjang", pin: "2222222"},
		{name: "bukan angka", pin: "22a222"},
		{name: "kosong", pin: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewAuthService(newFakeUserStore(user), "secret-test")
			if _, _, err := svc.LoginByPIN(context.Background(), tt.pin); !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("LoginByPIN error = %v, want ErrInvalidCredentials", err)
			}
		})
	}
}

func TestLoginByPINUserNonaktif(t *testing.T) {
	user := newTestUser(t, "222222")
	user.Aktif = false
	svc := NewAuthService(newFakeUserStore(user), "secret-test")

	if _, _, err := svc.LoginByPIN(context.Background(), "222222"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("LoginByPIN error = %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginByPINDatabaseUnavailable(t *testing.T) {
	store := &fakeUserStore{err: repository.ErrDatabaseUnavailable}
	svc := NewAuthService(store, "secret-test")

	if _, _, err := svc.LoginByPIN(context.Background(), "222222"); !errors.Is(err, ErrAuthUnavailable) {
		t.Fatalf("LoginByPIN error = %v, want ErrAuthUnavailable", err)
	}
}

func TestAuthenticateTokenTidakValid(t *testing.T) {
	user := newTestUser(t, "222222")
	store := newFakeUserStore(user)
	svc := NewAuthService(store, "secret-test")

	_, token, err := svc.LoginByPIN(context.Background(), "222222")
	if err != nil {
		t.Fatalf("LoginByPIN error = %v", err)
	}

	otherSvc := NewAuthService(store, "secret-lain")
	expiredSvc := NewAuthService(store, "secret-test")
	expiredSvc.ttl = -time.Minute
	_, expiredToken, err := expiredSvc.LoginByPIN(context.Background(), "222222")
	if err != nil {
		t.Fatalf("LoginByPIN expired error = %v", err)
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
	user := newTestUser(t, "222222")
	store := newFakeUserStore(user)
	svc := NewAuthService(store, "secret-test")

	_, token, err := svc.LoginByPIN(context.Background(), "222222")
	if err != nil {
		t.Fatalf("LoginByPIN error = %v", err)
	}

	user.Aktif = false
	if _, err := svc.Authenticate(context.Background(), token); !errors.Is(err, ErrInvalidSession) {
		t.Fatalf("Authenticate error = %v, want ErrInvalidSession", err)
	}
}

func TestAuthenticateUserDihapus(t *testing.T) {
	user := newTestUser(t, "222222")
	store := newFakeUserStore(user)
	svc := NewAuthService(store, "secret-test")

	_, token, err := svc.LoginByPIN(context.Background(), "222222")
	if err != nil {
		t.Fatalf("LoginByPIN error = %v", err)
	}

	delete(store.byID, user.ID)
	if _, err := svc.Authenticate(context.Background(), token); !errors.Is(err, ErrInvalidSession) {
		t.Fatalf("Authenticate error = %v, want ErrInvalidSession", err)
	}
}

func TestAuthenticateDatabaseUnavailable(t *testing.T) {
	user := newTestUser(t, "222222")
	store := newFakeUserStore(user)
	svc := NewAuthService(store, "secret-test")

	_, token, err := svc.LoginByPIN(context.Background(), "222222")
	if err != nil {
		t.Fatalf("LoginByPIN error = %v", err)
	}

	store.err = repository.ErrDatabaseUnavailable
	if _, err := svc.Authenticate(context.Background(), token); !errors.Is(err, ErrAuthUnavailable) {
		t.Fatalf("Authenticate error = %v, want ErrAuthUnavailable", err)
	}
}
