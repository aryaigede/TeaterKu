package repository

import (
	"context"

	"github.com/aryaigede/TeaterKu/app/model"
)

// ShowtimeRepository adalah akses data jadwal tayang.
//
// TODO(T32b): implementasi MongoDB beserta struct document dan constructor.
type ShowtimeRepository interface {
	// EnsureIndexes membuat index unik {studio._id, time_slots} khusus status
	// scheduled, dan index {start_time} untuk daftar per tanggal (RANCANGAN 6.3).
	EnsureIndexes(ctx context.Context) error
	// Create menyimpan jadwal dalam satu InsertOne. Jadwal yang berbagi satu
	// potongan waktu saja di studio yang sama ditolak index unik dan
	// diterjemahkan menjadi error jadwal bentrok (RANCANGAN 7.2), bukan
	// diperiksa dengan membaca lebih dulu.
	Create(ctx context.Context, showtime model.Showtime) (model.Showtime, error)
	FindByID(ctx context.Context, id string) (model.Showtime, error)
	// FindAll mengurutkan menurut start_time.
	FindAll(ctx context.Context, filter model.ShowtimeFilter) ([]model.Showtime, error)
	// UpdatePrice memakai filter {_id, version, status: scheduled} dan
	// $inc version dalam satu FindOneAndUpdate (RANCANGAN 7.4). Bila tidak ada
	// dokumen yang cocok karena version berbeda, hasilnya error VERSION_CONFLICT.
	UpdatePrice(ctx context.Context, id string, price, version int) (model.Showtime, error)
	// Cancel mengubah status menjadi cancelled. Service lalu menghitung
	// reservasi aktif; bila ada, ia memanggil Restore dan menjawab 409
	// SHOWTIME_HAS_RESERVATIONS. Urutan tulis dulu, baru periksa ini wajib
	// (RANCANGAN 7.3).
	Cancel(ctx context.Context, id string) error
	// Restore mengembalikan status jadwal yang baru dibatalkan menjadi scheduled.
	Restore(ctx context.Context, id string) error
}
