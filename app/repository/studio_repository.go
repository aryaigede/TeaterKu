package repository

import (
	"context"

	"github.com/aryaigede/TeaterKu/app/model"
)

// StudioRepository adalah akses data studio.
//
// TODO(T32b): implementasi MongoDB beserta struct document dan constructor.
type StudioRepository interface {
	// EnsureIndexes membuat index unik name dengan collation tanpa membedakan
	// huruf besar (RANCANGAN 6.3), sama seperti genres.
	EnsureIndexes(ctx context.Context) error
	// Create mengisi id dan waktu, lalu mengembalikan studio yang tersimpan.
	// Nama yang sudah dipakai menghasilkan ErrDuplicate.
	Create(ctx context.Context, studio model.Studio) (model.Studio, error)
	FindByID(ctx context.Context, id string) (model.Studio, error)
	FindAll(ctx context.Context) ([]model.Studio, error)
}
