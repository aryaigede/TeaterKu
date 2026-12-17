package model

import "time"

// Genre adalah kategori film.
type Genre struct {
	ID        string    `json:"id" example:"6ad56544b40373846866ed4a"`
	Name      string    `json:"name" example:"Drama"`
	CreatedAt time.Time `json:"created_at" example:"2026-12-18T03:10:22.481Z"`
}

// GenreSummary adalah salinan genre di dalam film, supaya daftar film bisa
// ditampilkan tanpa mencari genrenya satu per satu.
type GenreSummary struct {
	ID   string `json:"id" example:"6ad56544b40373846866ed4a"`
	Name string `json:"name" example:"Drama"`
}

// GenreRequest adalah isi POST /genres dan PUT /genres/:id.
type GenreRequest struct {
	Name string `json:"name" validate:"notblank,max=100" example:"Drama"`
}
