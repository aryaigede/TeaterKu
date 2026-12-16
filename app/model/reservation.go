package model

import "time"

// Status reservasi (RANCANGAN bagian 5).
const (
	ReservationConfirmed = "confirmed"
	ReservationCancelled = "cancelled"
)

// ReservationShowtime adalah salinan ringkas jadwal di dalam reservasi. Aman
// disalin karena film, studio, dan waktu pada jadwal tidak dapat diubah
// (aturan 5).
type ReservationShowtime struct {
	ID         string    `json:"id"`
	MovieTitle string    `json:"movie_title"`
	StudioName string    `json:"studio_name"`
	StartTime  time.Time `json:"start_time"`
}

// Reservation adalah pesanan satu user untuk satu jadwal. Seluruh kursinya
// disimpan dalam satu dokumen, sehingga tersimpan semua atau ditolak semua.
//
// PricePerSeat disalin dari jadwal saat memesan (aturan 12), jadi perubahan
// harga jadwal tidak mengubah reservasi lama. CancelledAt nil berarti belum
// dibatalkan.
type Reservation struct {
	ID           string              `json:"id"`
	UserID       string              `json:"user_id"`
	Showtime     ReservationShowtime `json:"showtime"`
	Seats        []string            `json:"seats"`
	PricePerSeat int                 `json:"price_per_seat"`
	TotalPrice   int                 `json:"total_price"`
	Status       string              `json:"status"`
	CreatedAt    time.Time           `json:"created_at"`
	CancelledAt  *time.Time          `json:"cancelled_at"`
}

// ReservationRequest adalah isi POST /reservations. Pemesan dan harga tidak ada
// di sini karena berasal dari token dan jadwal, bukan dari client.
//
// Tag unique membandingkan teks apa adanya, jadi "A5" dan " a5" masih lolos.
// Setelah label dirapikan, kursi ganda dan kecocokan dengan denah diperiksa lagi
// di reservation_rules.go (T33b, aturan 10).
type ReservationRequest struct {
	ShowtimeID string   `json:"showtime_id" validate:"notblank"`
	Seats      []string `json:"seats" validate:"required,min=1,max=6,unique,dive,required"`
}

// PatchReservationRequest adalah isi PATCH /reservations/:id. Satu-satunya
// perubahan yang diizinkan adalah membatalkan.
type PatchReservationRequest struct {
	Status string `json:"status" validate:"required,oneof=cancelled"`
}

// ReservationFilter adalah syarat daftar reservasi. UserID, ShowtimeID, dan
// Before yang kosong berarti tidak dipakai. Before adalah id reservasi terakhir
// di halaman sebelumnya.
type ReservationFilter struct {
	UserID     string
	ShowtimeID string
	Before     string
	Limit      int
}

// Seat adalah satu kursi pada denah. Label dibentuk sistem, misalnya "A5".
type Seat struct {
	Label string `json:"label"`
	Taken bool   `json:"taken"`
}

// SeatMap adalah isi GET /showtimes/:id/seats: seluruh kursi studio beserta
// status terisinya pada satu jadwal. Siapa pemesannya tidak ditampilkan.
type SeatMap struct {
	ShowtimeID  string `json:"showtime_id"`
	Rows        int    `json:"rows"`
	SeatsPerRow int    `json:"seats_per_row"`
	Seats       []Seat `json:"seats"`
}
