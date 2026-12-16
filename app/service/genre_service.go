package service

import (
	"context"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/helper"
)

// GenreService menerima request untuk fitur genre.
type GenreService struct {
	genres repository.GenreRepository
	movies repository.MovieRepository
}

// NewGenreService membuat GenreService dengan akses data genre dan film.
func NewGenreService(genres repository.GenreRepository, movies repository.MovieRepository) *GenreService {
	return &GenreService{genres: genres, movies: movies}
}

// List menangani GET /genres.
func (s *GenreService) List(c *fiber.Ctx) error {
	genres, err := s.genres.FindAll(c.UserContext())
	if err != nil {
		return err
	}
	if genres == nil {
		genres = []model.Genre{}
	}
	return helper.OK(c, "daftar genre berhasil diambil", genres)
}

// Create menangani POST /genres.
// TODO(T31b): validasi input (nama wajib diisi), simpan genre baru,
// kembalikan 201 + header Location, atau 409 CONFLICT bila nama ganda beda
// huruf besar-kecil (RANCANGAN bagian 5, 6.3, dan 8).
func (s *GenreService) Create(*fiber.Ctx) error {
	return helper.NotImplemented()
}

// Replace menangani PUT /genres/:id.
// TODO(T31b): validasi nama baru, tangani 400 untuk id salah format, 404 bila
// genre tidak ditemukan, 409 CONFLICT bila nama ganda, serta sinkronkan
// movies.genre.name lewat UpdateMany (RANCANGAN bagian 5, 6.1, 6.3, dan 8).
func (s *GenreService) Replace(*fiber.Ctx) error {
	return helper.NotImplemented()
}

// Delete menangani DELETE /genres/:id.
// TODO(T31b): tangani 400 untuk id salah format, 404 bila tidak ada, dan tolak
// 409 GENRE_IN_USE jika genre masih dipakai film (RANCANGAN bagian 5, 6.3, 8).
func (s *GenreService) Delete(*fiber.Ctx) error {
	return helper.NotImplemented()
}

// updateAndSync mengubah nama genre lalu menyelaraskan salinannya di koleksi
// movies lewat UpdateMany.
func (s *GenreService) updateAndSync(ctx context.Context, id, name string) (model.Genre, error) {
	updated, err := s.genres.Update(ctx, id, name)
	if err != nil {
		return model.Genre{}, err
	}
	if err := s.movies.UpdateGenreName(ctx, updated.ID, updated.Name); err != nil {
		return model.Genre{}, err
	}
	return updated, nil
}

// deleteIfUnused mengunci genre terlebih dahulu (BeginDelete) sebelum memeriksa
// apakah masih dipakai film aktif, sehingga tidak ada film baru yang bisa dibuat
// dengan genre ini di celah waktu penghapusan.
func (s *GenreService) deleteIfUnused(ctx context.Context, id string) error {
	if err := s.genres.BeginDelete(ctx, id); err != nil {
		return err
	}

	inUse, err := s.movies.ExistsByGenreID(ctx, id)
	if err != nil {
		_ = s.genres.RevertDelete(ctx, id)
		return err
	}
	if inUse {
		if revertErr := s.genres.RevertDelete(ctx, id); revertErr != nil {
			return revertErr
		}
		return helper.Conflict(helper.CodeGenreInUse, "genre masih digunakan oleh film")
	}

	return s.genres.Delete(ctx, id)
}
