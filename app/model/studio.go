package model

import "time"

// Studio adalah ruang tayang. Denah kursinya cukup disimpan sebagai jumlah baris
// dan kursi per baris; label kursi (A1, A2, ...) dibentuk sistem (aturan 7).
type Studio struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Rows        int       `json:"rows"`
	SeatsPerRow int       `json:"seats_per_row"`
	CreatedAt   time.Time `json:"created_at"`
}

// StudioRequest adalah isi POST /studios. Baris dibatasi 26 karena labelnya
// memakai huruf A sampai Z. Ukuran denah tidak dapat diubah setelah studio
// dibuat (aturan 8), jadi tidak ada request untuk mengubahnya.
type StudioRequest struct {
	Name        string `json:"name" validate:"notblank,max=100"`
	Rows        int    `json:"rows" validate:"min=1,max=26"`
	SeatsPerRow int    `json:"seats_per_row" validate:"min=1,max=30"`
}
