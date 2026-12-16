package repository

import (
	"context"
	"time"

	"github.com/aryaigede/TeaterKu/app/model"
)

// ReservationRepository adalah akses data reservasi.
//
// TODO(T33b): implementasi MongoDB beserta struct document dan constructor.
type ReservationRepository interface {
	// EnsureIndexes membuat index unik {showtime._id, seats} khusus status
	// confirmed, serta index untuk daftar milik user dan laporan (RANCANGAN 6.3).
	EnsureIndexes(ctx context.Context) error
	// Create menyimpan reservasi dalam satu InsertOne. Bila satu saja kursinya
	// sudah dipesan, index unik menolak seluruh dokumen dan hasilnya error kursi
	// terisi (RANCANGAN 7.1), bukan diperiksa dengan membaca lebih dulu.
	Create(ctx context.Context, reservation model.Reservation) (model.Reservation, error)
	FindByID(ctx context.Context, id string) (model.Reservation, error)
	// FindAll mengurutkan dari reservasi terbaru. Nilai bool bernilai true bila
	// masih ada reservasi setelah halaman ini.
	FindAll(ctx context.Context, filter model.ReservationFilter) ([]model.Reservation, bool, error)
	// FindTakenSeats mengembalikan label kursi pada reservasi confirmed untuk satu
	// jadwal. Hasilnya hanya untuk ditampilkan; penjaga kursi ganda tetap index
	// unik di Create.
	FindTakenSeats(ctx context.Context, showtimeID string) ([]string, error)
	// CountActive menghitung reservasi confirmed pada satu jadwal, dipakai saat
	// jadwal dibatalkan (RANCANGAN 7.3).
	CountActive(ctx context.Context, showtimeID string) (int64, error)
	// Cancel membatalkan reservasi atas permintaan user. Pemilik, status
	// confirmed, dan start_time paling cepat earliestStart diperiksa di dalam
	// filter satu FindOneAndUpdate. Bila tidak ada yang cocok hasilnya
	// ErrNotFound, lalu service membaca reservasinya untuk menentukan alasannya.
	Cancel(ctx context.Context, id, userID string, earliestStart time.Time) (model.Reservation, error)
	// Withdraw menarik reservasi yang baru dibuat karena jadwalnya ternyata sedang
	// atau sudah dibatalkan (RANCANGAN 7.3). Batas 1 jam tidak berlaku di sini.
	Withdraw(ctx context.Context, id string) error
}
