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

// GenreRequest adalah isi POST /genres dan PUT /genres/:id. Batas 100 karakter
// diperiksa service setelah spasi di tepi dibuang; maxLength hanya untuk Swagger.
type GenreRequest struct {
	Name string `json:"name" validate:"notblank" binding:"required" maxLength:"100" example:"Musikal"`
}
