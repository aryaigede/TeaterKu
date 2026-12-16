package model

import "time"

// Genre adalah kategori film.
type Genre struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// GenreSummary adalah salinan genre di dalam film, supaya daftar film bisa
// ditampilkan tanpa mencari genrenya satu per satu.
type GenreSummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// GenreRequest adalah isi POST /genres dan PUT /genres/:id.
type GenreRequest struct {
	Name string `json:"name" validate:"notblank,max=100"`
}
