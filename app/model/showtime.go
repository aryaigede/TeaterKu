package model

import "time"

// Status jadwal tayang (RANCANGAN bagian 5). ShowtimeCancelling hanya sementara,
// selama reservasi aktifnya diperiksa. Jadwalnya sudah tidak bisa dipesan, tetapi
// slot waktunya masih terkunci supaya pembatalan bisa diurungkan (RANCANGAN 7.3).
const (
	ShowtimeScheduled  = "scheduled"
	ShowtimeCancelling = "cancelling"
	ShowtimeCancelled  = "cancelled"
)

// ShowtimeMovie adalah salinan ringkas film di dalam jadwal. Aman disalin karena
// film pada jadwal tidak dapat diubah (aturan 5).
type ShowtimeMovie struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	DurationMinutes int    `json:"duration_minutes"`
}

// ShowtimeStudio adalah salinan ringkas studio di dalam jadwal, termasuk ukuran
// denah supaya denah kursi bisa dibentuk tanpa membaca koleksi studios.
type ShowtimeStudio struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Rows        int    `json:"rows"`
	SeatsPerRow int    `json:"seats_per_row"`
}

// Showtime adalah jadwal tayang satu film di satu studio.
//
// EndTime dihitung sistem: mulai + durasi + 15 menit bersih-bersih, dibulatkan
// ke atas ke kelipatan 15 menit (aturan 3). TimeSlots adalah potongan 15 menit
// dari StartTime sampai sebelum EndTime; potongan ini dijaga index unik agar dua
// jadwal di studio yang sama tidak bertumpuk (RANCANGAN 7.2). TimeSlots hanya
// dipakai untuk penyimpanan, jadi tidak dikirim ke client.
type Showtime struct {
	ID        string         `json:"id"`
	Movie     ShowtimeMovie  `json:"movie"`
	Studio    ShowtimeStudio `json:"studio"`
	StartTime time.Time      `json:"start_time"`
	EndTime   time.Time      `json:"end_time"`
	TimeSlots []time.Time    `json:"-"`
	Price     int            `json:"price"`
	Status    string         `json:"status"`
	Version   int            `json:"version"`
	CreatedAt time.Time      `json:"created_at"`
}

// ShowtimeRequest adalah isi POST /showtimes. Syarat start_time di masa depan
// dan jatuh di kelipatan 15 menit diperiksa di showtime_rules.go (T32b), bukan
// di tag, karena bergantung pada waktu sekarang.
//
// Format movie_id dan studio_id tidak diperiksa di sini: id salah format dijawab
// 400 oleh repository, sama seperti genre_id pada film.
type ShowtimeRequest struct {
	MovieID   string    `json:"movie_id" validate:"notblank"`
	StudioID  string    `json:"studio_id" validate:"notblank"`
	StartTime time.Time `json:"start_time" validate:"required"`
	Price     int       `json:"price" validate:"min=1"`
}

// ShowtimePriceRequest adalah isi PATCH /showtimes/:id. Hanya harga yang boleh
// diubah (aturan 5). Version dipakai untuk optimistic locking (RANCANGAN 7.4):
// client mengirim version yang terakhir dibacanya, dimulai dari 1.
type ShowtimePriceRequest struct {
	Price   int `json:"price" validate:"min=1"`
	Version int `json:"version" validate:"min=1"`
}

// ShowtimeFilter adalah syarat daftar jadwal. From dan To adalah awal dan akhir
// satu tanggal menurut APP_TIMEZONE, sudah diubah ke UTC oleh service. MovieID
// yang kosong berarti tidak dipakai.
type ShowtimeFilter struct {
	From    time.Time
	To      time.Time
	MovieID string
}
