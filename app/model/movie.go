package model

import "time"

// Movie adalah film yang masih aktif. Film yang sudah dihapus disaring oleh
// repository, jadi deleted_at tidak muncul di sini.
type Movie struct {
	ID              string       `json:"id" example:"6ad56544b40373846866ed4a"`
	Title           string       `json:"title" example:"Laskar Pelangi"`
	Description     string       `json:"description" example:"Kisah sepuluh anak di Belitung"`
	PosterURL       string       `json:"poster_url" example:"https://example.com/poster.jpg"`
	DurationMinutes int          `json:"duration_minutes" example:"124"`
	Genre           GenreSummary `json:"genre"`
	CreatedAt       time.Time    `json:"created_at" example:"2026-12-18T03:10:22.481Z"`
	UpdatedAt       time.Time    `json:"updated_at" example:"2026-12-18T03:10:22.481Z"`
}

// MovieRequest adalah isi POST dan PUT. Keduanya mengirim data film lengkap,
// jadi pada PUT field opsional yang tidak dikirim akan dikosongkan.
//
// Format genre_id tidak diperiksa di sini: id salah format dijawab 400 oleh
// repository, bukan 422.
//
// Tag binding dan example hanya dibaca swag untuk dokumentasi, tidak oleh
// validator. binding menandai field wajib, karena swag tidak mengenal notblank.
type MovieRequest struct {
	Title           string `json:"title" validate:"notblank,max=200" binding:"required" example:"Laskar Pelangi"`
	Description     string `json:"description" validate:"max=2000" example:"Kisah sepuluh anak di Belitung"`
	PosterURL       string `json:"poster_url" validate:"optional_url,max=500" example:"https://example.com/poster.jpg"`
	DurationMinutes int    `json:"duration_minutes" validate:"min=1,max=600" binding:"required" example:"124"`
	GenreID         string `json:"genre_id" validate:"notblank" binding:"required" example:"6ad56544b40373846866ed4a"`
}

// PatchMovieRequest adalah isi PATCH. Pointer membedakan field yang tidak
// dikirim (nil, dibiarkan) dari field yang sengaja dikosongkan ("").
type PatchMovieRequest struct {
	Title           *string `json:"title" validate:"omitnil,notblank,max=200" example:"Laskar Pelangi (Versi Panjang)"`
	Description     *string `json:"description" validate:"omitnil,max=2000" example:"Kisah sepuluh anak di Belitung"`
	PosterURL       *string `json:"poster_url" validate:"omitnil,optional_url,max=500" example:"https://example.com/poster.jpg"`
	DurationMinutes *int    `json:"duration_minutes" validate:"omitnil,min=1,max=600" example:"150"`
	GenreID         *string `json:"genre_id" validate:"omitnil,notblank" example:"6ad56544b40373846866ed4a"`
}

// MovieFilter adalah syarat daftar film. Search, GenreID, dan Before yang kosong
// berarti tidak dipakai. Before adalah id film terakhir di halaman sebelumnya.
type MovieFilter struct {
	Search  string
	GenreID string
	Before  string
	Limit   int
}

// MovieChanges berisi field film yang akan diubah. Field nil dibiarkan.
type MovieChanges struct {
	Title           *string
	Description     *string
	PosterURL       *string
	DurationMinutes *int
	Genre           *GenreSummary
}
