package model

import "time"

// Movie adalah film yang masih aktif. Film yang sudah dihapus disaring oleh
// repository, jadi deleted_at tidak muncul di sini.
type Movie struct {
	ID              string       `json:"id"`
	Title           string       `json:"title"`
	Description     string       `json:"description"`
	PosterURL       string       `json:"poster_url"`
	DurationMinutes int          `json:"duration_minutes"`
	Genre           GenreSummary `json:"genre"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

// MovieRequest adalah isi POST dan PUT. Keduanya mengirim data film lengkap,
// jadi pada PUT field opsional yang tidak dikirim akan dikosongkan.
//
// Format genre_id tidak diperiksa di sini: id salah format dijawab 400 oleh
// repository, bukan 422.
type MovieRequest struct {
	Title           string `json:"title" validate:"notblank,max=200"`
	Description     string `json:"description" validate:"max=2000"`
	PosterURL       string `json:"poster_url" validate:"optional_url,max=500"`
	DurationMinutes int    `json:"duration_minutes" validate:"min=1,max=600"`
	GenreID         string `json:"genre_id" validate:"notblank"`
}

// PatchMovieRequest adalah isi PATCH. Pointer membedakan field yang tidak
// dikirim (nil, dibiarkan) dari field yang sengaja dikosongkan ("").
type PatchMovieRequest struct {
	Title           *string `json:"title" validate:"omitnil,notblank,max=200"`
	Description     *string `json:"description" validate:"omitnil,max=2000"`
	PosterURL       *string `json:"poster_url" validate:"omitnil,optional_url,max=500"`
	DurationMinutes *int    `json:"duration_minutes" validate:"omitnil,min=1,max=600"`
	GenreID         *string `json:"genre_id" validate:"omitnil,notblank"`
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
