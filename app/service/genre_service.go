package service

import (
	"context"
	"errors"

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
func (s *GenreService) Create(c *fiber.Ctx) error {
	var req model.GenreRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}
	name, err := normalizeGenreName(req.Name)
	if err != nil {
		return err
	}

	genre, err := s.genres.Create(c.UserContext(), name)
	if err != nil {
		return genreError(err)
	}
	return helper.Created(c, genreLocation(c.Path(), genre.ID), "genre berhasil dibuat", genre)
}

// Replace menangani PUT /genres/:id.
func (s *GenreService) Replace(c *fiber.Ctx) error {
	var req model.GenreRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}
	name, err := normalizeGenreName(req.Name)
	if err != nil {
		return err
	}

	genre, err := s.updateAndSync(c.UserContext(), c.Params("id"), name)
	if err != nil {
		return genreError(err)
	}
	return helper.OK(c, "genre berhasil diubah", genre)
}

// Delete menangani DELETE /genres/:id.
func (s *GenreService) Delete(c *fiber.Ctx) error {
	if err := s.deleteIfUnused(c.UserContext(), c.Params("id")); err != nil {
		return genreError(err)
	}
	return helper.NoContent(c)
}

// genreError menerjemahkan error repository menjadi AppError dengan pesan yang
// jelas, sementara AppError yang sudah jadi (mis. GENRE_IN_USE) atau error
// tak dikenal diteruskan apa adanya.
func genreError(err error) error {
	var result *helper.AppError
	switch {
	case errors.Is(err, repository.ErrNotFound):
		result = helper.NotFound("genre tidak ditemukan")
	case errors.Is(err, repository.ErrInvalidID):
		result = helper.BadRequest("format id genre tidak valid")
	case errors.Is(err, repository.ErrDuplicate):
		result = helper.Conflict(helper.CodeConflict, "nama genre sudah ada")
	default:
		return err
	}
	result.Err = err
	return result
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
