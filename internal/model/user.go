package model

// Peran staf sesuai CHECK constraint pada tabel users.
const (
	RoleAdmin   = "admin"
	RoleKasir   = "kasir"
	RoleBarista = "barista"
	RoleKoki    = "koki"
)

// User mewakili akun staf kedai.
type User struct {
	ID       int64
	Nama     string
	Username string
	PinHash  string
	Role     string
	Aktif    bool
}
