package repository

import (
	"context"
	"sync"

	"landing-page-pkl/internal/model"
)

// demoUserPinHashes adalah hash PIN demo yang sama dengan 002_seed.sql.
// Dipakai hanya saat DATABASE_URL kosong agar layar kasir bisa dicoba lokal.
var demoUserPinHashes = map[string]string{
	"admin": "$2a$10$5aEK.5Vw3D2tfT/eyFQmsuFLsU2nkBwdtG9Uu.G5N5vTVWSr4RdbS",
	"naya":  "$2a$10$xNfOnas877OJPGC1EKMucuqIhpy.upSjkskigsHKD/0XlVjPdBDgG",
	"bagas": "$2a$10$wJFlmyBzOByniGnGryXFZeomXV5i1ec.F.Er6V7YbnAkavSJE4Q2e",
	"sari":  "$2a$10$UmkuHqJAp1X5ofiCNiHXgO46ZSEfuuODnMM5kHFmgtbAnkNspfeJq",
}

// DemoUserRepository menyediakan staf contoh di memori ketika database belum
// dikonfigurasi. Ini hanya untuk pengembangan lokal; produksi selalu memakai DB.
type DemoUserRepository struct {
	mu    sync.Mutex
	users []*model.User
	byID  map[int64]*model.User
	next  int64
}

// NewDemoUserRepository membuat staf demo in-memory.
func NewDemoUserRepository() *DemoUserRepository {
	users := []*model.User{
		{ID: 1, Nama: "Admin Kedai", Username: "admin", PinHash: demoUserPinHashes["admin"], Role: model.RoleAdmin, Aktif: true},
		{ID: 2, Nama: "Naya", Username: "naya", PinHash: demoUserPinHashes["naya"], Role: model.RoleKasir, Aktif: true},
		{ID: 3, Nama: "Bagas", Username: "bagas", PinHash: demoUserPinHashes["bagas"], Role: model.RoleBarista, Aktif: true},
		{ID: 4, Nama: "Sari", Username: "sari", PinHash: demoUserPinHashes["sari"], Role: model.RoleKoki, Aktif: true},
	}

	byID := make(map[int64]*model.User, len(users))
	for _, user := range users {
		byID[user.ID] = user
	}
	return &DemoUserRepository{users: users, byID: byID, next: int64(len(users))}
}

// ListActive mengembalikan staf demo yang masih aktif.
func (r *DemoUserRepository) ListActive(_ context.Context) ([]*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	active := make([]*model.User, 0, len(r.users))
	for _, user := range r.users {
		if user.Aktif {
			active = append(active, user)
		}
	}
	return cloneUsers(active), nil
}

// FindByID mencari staf demo berdasarkan id.
func (r *DemoUserRepository) FindByID(_ context.Context, id int64) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	user, ok := r.byID[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	clone := *user
	return &clone, nil
}

// FindUser mencari staf demo untuk dashboard admin.
func (r *DemoUserRepository) FindUser(_ context.Context, id int64) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	user, ok := r.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	clone := *user
	return &clone, nil
}

// ListUsers mengembalikan seluruh staf demo.
func (r *DemoUserRepository) ListUsers(_ context.Context) ([]*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return cloneUsers(r.users), nil
}

// CreateUser menambahkan staf demo baru.
func (r *DemoUserRepository) CreateUser(_ context.Context, user *model.User) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for _, existing := range r.users {
		if existing.Username == user.Username {
			return nil, ErrDuplicate
		}
	}

	r.next++
	clone := *user
	clone.ID = r.next
	r.users = append(r.users, &clone)
	r.byID[clone.ID] = &clone
	return &clone, nil
}

// UpdateUser mengubah data staf demo tanpa PIN.
func (r *DemoUserRepository) UpdateUser(_ context.Context, user *model.User) (*model.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, ok := r.byID[user.ID]
	if !ok {
		return nil, ErrNotFound
	}
	for _, other := range r.users {
		if other.ID != user.ID && other.Username == user.Username {
			return nil, ErrDuplicate
		}
	}

	existing.Nama = user.Nama
	existing.Username = user.Username
	existing.Role = user.Role
	existing.Aktif = user.Aktif

	clone := *existing
	return &clone, nil
}

// UpdateUserPIN mengganti hash PIN staf demo.
func (r *DemoUserRepository) UpdateUserPIN(_ context.Context, id int64, pinHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, ok := r.byID[id]
	if !ok {
		return ErrNotFound
	}
	user.PinHash = pinHash
	return nil
}

// CountActiveAdmins menghitung admin demo yang masih aktif.
func (r *DemoUserRepository) CountActiveAdmins(_ context.Context) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	count := 0
	for _, user := range r.users {
		if user.Role == model.RoleAdmin && user.Aktif {
			count++
		}
	}
	return count, nil
}

func cloneUsers(users []*model.User) []*model.User {
	out := make([]*model.User, 0, len(users))
	for _, user := range users {
		clone := *user
		out = append(out, &clone)
	}
	return out
}
