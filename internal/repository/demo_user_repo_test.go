package repository

import (
	"context"
	"errors"
	"testing"

	"landing-page-pkl/internal/model"
)

func TestDemoUserRepositoryHanyaStafAktifUntukLogin(t *testing.T) {
	repo := NewDemoUserRepository()
	ctx := context.Background()

	active, err := repo.ListActive(ctx)
	if err != nil {
		t.Fatalf("ListActive = %v", err)
	}
	if len(active) != 4 {
		t.Fatalf("ListActive awal = %d, want 4", len(active))
	}

	if _, err := repo.UpdateUser(ctx, &model.User{
		ID: 2, Nama: "Naya", Username: "naya", Role: model.RoleKasir, Aktif: false,
	}); err != nil {
		t.Fatalf("UpdateUser = %v", err)
	}

	active, err = repo.ListActive(ctx)
	if err != nil {
		t.Fatalf("ListActive = %v", err)
	}
	if len(active) != 3 {
		t.Fatalf("ListActive setelah nonaktif = %d, want 3", len(active))
	}
	for _, user := range active {
		if user.ID == 2 {
			t.Errorf("staf nonaktif masih muncul di ListActive")
		}
	}

	all, err := repo.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers = %v", err)
	}
	if len(all) != 4 {
		t.Errorf("ListUsers = %d, want 4", len(all))
	}

	if _, err := repo.FindUser(ctx, 2); err != nil {
		t.Errorf("FindUser staf nonaktif = %v, want tetap ditemukan", err)
	}
}

func TestDemoUserRepositoryKelolaStaf(t *testing.T) {
	repo := NewDemoUserRepository()
	ctx := context.Background()

	if _, err := repo.CreateUser(ctx, &model.User{
		Nama: "Duplikat", Username: "naya", Role: model.RoleKasir, Aktif: true,
	}); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("CreateUser duplikat = %v, want ErrDuplicate", err)
	}

	created, err := repo.CreateUser(ctx, &model.User{
		Nama: "Kasir Baru", Username: "kasir.baru", Role: model.RoleKasir, Aktif: true,
	})
	if err != nil {
		t.Fatalf("CreateUser = %v", err)
	}
	if created.ID != 5 {
		t.Errorf("ID staf baru = %d, want 5", created.ID)
	}

	if err := repo.UpdateUserPIN(ctx, created.ID, "hash-baru"); err != nil {
		t.Fatalf("UpdateUserPIN = %v", err)
	}
	if err := repo.UpdateUserPIN(ctx, 999, "hash"); !errors.Is(err, ErrNotFound) {
		t.Errorf("UpdateUserPIN id tidak ada = %v, want ErrNotFound", err)
	}

	count, err := repo.CountActiveAdmins(ctx)
	if err != nil {
		t.Fatalf("CountActiveAdmins = %v", err)
	}
	if count != 1 {
		t.Errorf("CountActiveAdmins = %d, want 1", count)
	}
}
