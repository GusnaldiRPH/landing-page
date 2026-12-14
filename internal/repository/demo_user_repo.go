package repository

import (
	"context"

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
	users []*model.User
	byID  map[int64]*model.User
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
	return &DemoUserRepository{users: users, byID: byID}
}

// ListActive mengembalikan seluruh staf demo.
func (r *DemoUserRepository) ListActive(_ context.Context) ([]*model.User, error) {
	return r.users, nil
}

// FindByID mencari staf demo berdasarkan id.
func (r *DemoUserRepository) FindByID(_ context.Context, id int64) (*model.User, error) {
	user, ok := r.byID[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return user, nil
}
