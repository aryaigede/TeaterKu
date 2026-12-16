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
	// scheduled dan cancelling, serta index {start_time} untuk daftar per tanggal
	// (RANCANGAN 6.3).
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
	// BeginCancel mengubah status dari scheduled menjadi cancelling. Service lalu
	// menghitung reservasi aktif: bila ada, ia memanggil RevertCancel dan menjawab
	// 409 SHOWTIME_HAS_RESERVATIONS; bila tidak ada, ia memanggil FinishCancel.
	// Urutan tulis dulu, baru periksa ini wajib (RANCANGAN 7.3).
	//
	// Status asal selalu ikut di filter, jadi dari beberapa pembatalan serentak
	// hanya satu yang berjalan.
	BeginCancel(ctx context.Context, id string) error
	// FinishCancel mengubah status dari cancelling menjadi cancelled. Baru di sini
	// slot waktunya dilepas dan bisa dipakai jadwal lain.
	FinishCancel(ctx context.Context, id string) error
	// RevertCancel mengembalikan status dari cancelling menjadi scheduled.
	RevertCancel(ctx context.Context, id string) error
}
