package model

import "time"

// User adalah akun pengguna. PasswordHash berisi hash bcrypt dan tidak pernah
// ikut dikirim ke client (json:"-"). Role berisi nama role, misalnya "user".
type User struct {
	ID           string    `json:"id" example:"6ad56544b40373846866ed4a"`
	Username     string    `json:"username" example:"budi"`
	Email        string    `json:"email" example:"budi@example.com"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role" example:"user"`
	IsActive     bool      `json:"is_active" example:"true"`
	CreatedAt    time.Time `json:"created_at" example:"2026-12-18T03:10:22.481Z"`
}

// Role adalah peran beserta permission-nya. ID-nya adalah nama role itu
// sendiri ("admin", "user"), sesuai RANCANGAN bagian 6.1.
type Role struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

// UserFilter adalah syarat daftar user. Before adalah id user terakhir di
// halaman sebelumnya; kosong berarti dari awal.
type UserFilter struct {
	Before string
	Limit  int
}

// ChangeRoleRequest adalah isi PATCH /users/:id/role. Apakah rolenya dikenal
// diperiksa service terhadap data di koleksi roles, bukan di tag validasi.
type ChangeRoleRequest struct {
	Role string `json:"role" validate:"notblank,max=50" binding:"required" example:"admin"`
}
