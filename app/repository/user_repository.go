package repository

import (
	"context"

	"github.com/aryaigede/TeaterKu/app/model"
)

// UserRepository adalah akses data user. Implementasi MongoDB-nya dibuat di
// T30b; sampai saat itu hanya kontraknya yang ada.
type UserRepository interface {
	// EnsureIndexes membuat index unik username dan email dengan collation
	// tanpa pembeda huruf besar-kecil (RANCANGAN bagian 6.3).
	EnsureIndexes(ctx context.Context) error
	// Create mengisi id dan waktu. Username atau email yang sudah dipakai
	// mengembalikan ErrDuplicate.
	Create(ctx context.Context, user model.User) (model.User, error)
	FindByID(ctx context.Context, id string) (model.User, error)
	// FindByEmail harus memakai collation yang sama dengan index-nya, kalau
	// tidak "Andi@x.com" tidak ditemukan saat dicari dengan "ANDI@x.com".
	FindByEmail(ctx context.Context, email string) (model.User, error)
	// FindAll mengurutkan dari user terbaru. Nilai bool bernilai true bila
	// masih ada user setelah halaman ini.
	FindAll(ctx context.Context, filter model.UserFilter) ([]model.User, bool, error)
	// UpdateRole mengganti role satu user, lalu mengembalikan hasil akhirnya.
	UpdateRole(ctx context.Context, id, role string) (model.User, error)
}
