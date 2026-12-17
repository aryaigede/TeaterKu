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
//
// @Summary Daftar genre
// @Tags genre
// @Produce json
// @Success 200 {object} model.SuccessResponse{data=[]model.Genre}
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /genres [get]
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
//
// @Summary Tambah genre
// @Description Butuh permission genre:manage. Nama genre harus unik tanpa membedakan huruf besar-kecil.
// @Tags genre
// @Accept json
// @Produce json
// @Param body body model.GenreRequest true "Data genre"
// @Security BearerAuth
// @Success 201 {object} model.SuccessResponse{data=model.Genre}
// @Header 201 {string} Location "Alamat genre yang baru dibuat"
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: JSON rusak atau isi kosong"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: belum login, atau token salah atau kedaluwarsa"
// @Failure 403 {object} model.ErrorResponse "FORBIDDEN: tidak punya izin"
// @Failure 409 {object} model.ErrorResponse "CONFLICT: nama genre sudah ada"
// @Failure 415 {object} model.ErrorResponse "UNSUPPORTED_MEDIA_TYPE: Content-Type bukan application/json"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: nama genre wajib diisi dan maksimal 100 karakter"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /genres [post]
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
//
// @Summary Ganti nama genre
// @Description Butuh permission genre:manage. Nama baru turut diselaraskan ke daftar film yang memakai genre ini.
// @Tags genre
// @Accept json
// @Produce json
// @Param id path string true "Id genre" example(6ad56544b40373846866ed4a)
// @Param body body model.GenreRequest true "Nama genre baru"
// @Security BearerAuth
// @Success 200 {object} model.SuccessResponse{data=model.Genre}
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: JSON rusak atau format id genre tidak valid"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: belum login, atau token salah atau kedaluwarsa"
// @Failure 403 {object} model.ErrorResponse "FORBIDDEN: tidak punya izin"
// @Failure 404 {object} model.ErrorResponse "NOT_FOUND: genre tidak ditemukan"
// @Failure 409 {object} model.ErrorResponse "CONFLICT: nama genre sudah ada"
// @Failure 415 {object} model.ErrorResponse "UNSUPPORTED_MEDIA_TYPE: Content-Type bukan application/json"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: nama genre wajib diisi dan maksimal 100 karakter"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /genres/{id} [put]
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
//
// @Summary Hapus genre
// @Description Butuh permission genre:manage. Ditolak 409 GENRE_IN_USE jika genre masih dipakai film aktif.
// @Tags genre
// @Produce json
// @Param id path string true "Id genre" example(6ad56544b40373846866ed4a)
// @Security BearerAuth
// @Success 204
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: format id genre tidak valid"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: belum login, atau token salah atau kedaluwarsa"
// @Failure 403 {object} model.ErrorResponse "FORBIDDEN: tidak punya izin"
// @Failure 404 {object} model.ErrorResponse "NOT_FOUND: genre tidak ditemukan"
// @Failure 409 {object} model.ErrorResponse "GENRE_IN_USE: genre masih digunakan oleh film"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /genres/{id} [delete]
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
// movies.
func (s *GenreService) updateAndSync(ctx context.Context, id, name string) (model.Genre, error) {
	updated, err := s.genres.Update(ctx, id, name)
	if err != nil {
		return model.Genre{}, err
	}
	if err := s.movies.UpdateGenreName(ctx, updated.ID, updated.Name); err != nil {
		return model.Genre{}, err
	}

	latest, err := syncGenreName(ctx, s.genres, s.movies, model.GenreSummary{ID: updated.ID, Name: updated.Name})
	if errors.Is(err, repository.ErrNotFound) {
		// Genre dihapus sesudah namanya diganti, jadi penggantian ini tetap berhasil.
		return updated, nil
	}
	return latest, err
}

// syncGenreName dipanggil setelah written.Name tersimpan di film. Di antara
// membaca genre dan menyimpan film, nama genre bisa sudah diganti orang lain.
// Karena itu genre dibaca ulang, dan film diperbaiki sampai namanya sama.
// Perulangannya berhenti sendiri: ia hanya berlanjut bila nama diganti lagi.
func syncGenreName(
	ctx context.Context, genres repository.GenreRepository, movies repository.MovieRepository, written model.GenreSummary,
) (model.Genre, error) {
	for {
		genre, err := genres.FindByID(ctx, written.ID)
		if err != nil || genre.Name == written.Name {
			return genre, err
		}
		if err := movies.UpdateGenreName(ctx, genre.ID, genre.Name); err != nil {
			return model.Genre{}, err
		}
		written.Name = genre.Name
	}
}

// deleteIfUnused menulis tanda hapus dulu, baru memeriksa film. MovieService
// melakukan kebalikannya: menyimpan film dulu, baru memeriksa genre. Dengan
// urutan itu, paling tidak salah satu pihak melihat tulisan pihak lain.
func (s *GenreService) deleteIfUnused(ctx context.Context, id string) error {
	if err := s.genres.BeginDelete(ctx, id); err != nil {
		return err
	}

	inUse, err := s.movies.ExistsByGenreID(ctx, id)
	if err != nil {
		// Bila pembatalan juga gagal, tandanya kedaluwarsa sendiri.
		return errors.Join(err, s.genres.RevertDelete(ctx, id))
	}
	if inUse {
		if revertErr := s.genres.RevertDelete(ctx, id); revertErr != nil {
			return revertErr
		}
		return helper.Conflict(helper.CodeGenreInUse, "genre masih digunakan oleh film")
	}

	return s.genres.Delete(ctx, id)
}
