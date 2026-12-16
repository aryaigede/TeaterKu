package repository

import (
	"context"
	"time"

	"github.com/aryaigede/TeaterKu/app/model"
)

// TokenRepository adalah akses data refresh token. Implementasi MongoDB-nya
// dibuat di T30b.
type TokenRepository interface {
	// EnsureIndexes membuat index unik token_hash, index TTL expires_at, dan
	// index user_id.
	EnsureIndexes(ctx context.Context) error
	// Create menyimpan token baru. Yang diterima sudah berupa hash.
	Create(ctx context.Context, token model.RefreshToken) error
	// Revoke mencari token yang masih aktif (hash cocok, belum dicabut, dan
	// expires_at setelah now), mencabutnya, lalu mengembalikannya, semuanya
	// dalam satu FindOneAndUpdate. Dengan begitu satu token hanya bisa dipakai
	// sekali walaupun dikirim dua kali bersamaan. Token yang tidak ada, sudah
	// dicabut, atau kedaluwarsa mengembalikan ErrNotFound.
	//
	// now dikirim dari luar karena TTL index menghapus dokumen secara berkala,
	// bukan tepat waktu, jadi pemeriksaan kedaluwarsa tetap harus ada di query.
	Revoke(ctx context.Context, tokenHash string, now time.Time) (model.RefreshToken, error)
}
