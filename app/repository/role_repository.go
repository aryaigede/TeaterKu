package repository

import (
	"context"

	"github.com/aryaigede/TeaterKu/app/model"
)

// RoleRepository adalah akses data role. Implementasi MongoDB-nya dibuat di
// T30b.
type RoleRepository interface {
	// FindAll membaca semua role. Dipanggil sekali saat aplikasi menyala untuk
	// membangun helper.Authorizer, sehingga role baru berlaku setelah aplikasi
	// dijalankan ulang.
	FindAll(ctx context.Context) ([]model.Role, error)
	FindByID(ctx context.Context, id string) (model.Role, error)
	// EnsureExists dipakai seeder. Hasilnya true hanya bila role baru benar-benar
	// dibuat, jadi seed aman dijalankan berulang kali.
	EnsureExists(ctx context.Context, role model.Role) (bool, error)
}
