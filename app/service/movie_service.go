package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/helper"
)

// MovieService menerima request tentang film.
type MovieService struct {
	movies repository.MovieRepository
	genres repository.GenreRepository
}

func NewMovieService(movies repository.MovieRepository, genres repository.GenreRepository) *MovieService {
	return &MovieService{movies: movies, genres: genres}
}

// Create menangani POST /movies.
//
// @Summary Tambah film
// @Description Butuh permission movie:manage. Ambil genre_id dari GET /genres.
// @Tags film
// @Accept json
// @Produce json
// @Param body body model.MovieRequest true "Data film"
// @Security BearerAuth
// @Success 201 {object} model.SuccessResponse{data=model.Movie}
// @Header 201 {string} Location "Alamat film yang baru dibuat"
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: JSON rusak atau format genre_id salah"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: belum login, atau token salah atau kedaluwarsa"
// @Failure 403 {object} model.ErrorResponse "FORBIDDEN: tidak punya izin"
// @Failure 404 {object} model.ErrorResponse "NOT_FOUND: genre tidak ditemukan"
// @Failure 415 {object} model.ErrorResponse "UNSUPPORTED_MEDIA_TYPE: Content-Type bukan application/json"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: aturan film dilanggar, rinciannya di fields"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /movies [post]
func (s *MovieService) Create(c *fiber.Ctx) error {
	var req model.MovieRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}
	genre, err := s.findGenre(c.UserContext(), req.GenreID)
	if err != nil {
		return err
	}

	movie, err := s.movies.Create(c.UserContext(), newMovie(req, genre))
	if err != nil {
		return movieError(err)
	}
	if movie, err = s.confirmGenre(c.UserContext(), movie); err != nil {
		return undoMovie(err, func() error { return s.movies.SoftDelete(c.UserContext(), movie.ID) })
	}
	location := strings.TrimRight(c.Path(), "/") + "/" + movie.ID
	return helper.Created(c, location, "film berhasil dibuat", movie)
}

// List menangani GET /movies.
//
// @Summary Daftar film
// @Description Diurutkan dari film terbaru. Untuk halaman berikutnya, kirim meta.next_before sebagai before.
// @Tags film
// @Produce json
// @Param search query string false "Kata kunci judul"
// @Param genre_id query string false "Hanya film dengan genre ini"
// @Param before query string false "Id film terakhir di halaman sebelumnya"
// @Param limit query int false "Jumlah film per halaman" minimum(1) maximum(100) default(10)
// @Success 200 {object} model.ListResponse{data=[]model.Movie}
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: limit bukan angka, atau format genre_id atau before salah"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: limit di luar 1 sampai 100"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /movies [get]
func (s *MovieService) List(c *fiber.Ctx) error {
	limit, err := parseMovieLimit(c.Query("limit"))
	if err != nil {
		return err
	}

	movies, hasMore, err := s.movies.FindAll(c.UserContext(), model.MovieFilter{
		Search:  strings.TrimSpace(c.Query("search")),
		GenreID: c.Query("genre_id"),
		Before:  c.Query("before"),
		Limit:   limit,
	})
	if err != nil {
		return explain(err, "film tidak ditemukan", "format genre_id atau before tidak valid")
	}

	meta := model.Meta{Limit: limit, HasMore: hasMore}
	if hasMore {
		meta.NextBefore = movies[len(movies)-1].ID
	}
	return helper.List(c, "daftar film berhasil diambil", movies, meta)
}

// Detail menangani GET /movies/:id.
//
// @Summary Detail film
// @Tags film
// @Produce json
// @Param id path string true "Id film" example(6ad56544b40373846866ed4a)
// @Success 200 {object} model.SuccessResponse{data=model.Movie}
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: format id salah"
// @Failure 404 {object} model.ErrorResponse "NOT_FOUND: film tidak ditemukan atau sudah dihapus"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /movies/{id} [get]
func (s *MovieService) Detail(c *fiber.Ctx) error {
	movie, err := s.movies.FindByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return movieError(err)
	}
	return helper.OK(c, "film berhasil diambil", movie)
}

// Replace menangani PUT /movies/:id.
//
// @Summary Ganti seluruh data film
// @Description Butuh permission movie:manage. Field opsional yang tidak dikirim akan dikosongkan.
// @Tags film
// @Accept json
// @Produce json
// @Param id path string true "Id film" example(6ad56544b40373846866ed4a)
// @Param body body model.MovieRequest true "Data film lengkap"
// @Security BearerAuth
// @Success 200 {object} model.SuccessResponse{data=model.Movie}
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: JSON rusak atau format id salah"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: belum login, atau token salah atau kedaluwarsa"
// @Failure 403 {object} model.ErrorResponse "FORBIDDEN: tidak punya izin"
// @Failure 404 {object} model.ErrorResponse "NOT_FOUND: film atau genre tidak ditemukan"
// @Failure 415 {object} model.ErrorResponse "UNSUPPORTED_MEDIA_TYPE: Content-Type bukan application/json"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: aturan film dilanggar, rinciannya di fields"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /movies/{id} [put]
func (s *MovieService) Replace(c *fiber.Ctx) error {
	var req model.MovieRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}
	genre, err := s.findGenre(c.UserContext(), req.GenreID)
	if err != nil {
		return err
	}
	return s.update(c, replaceMovie(req, genre))
}

// Patch menangani PATCH /movies/:id.
//
// @Summary Ubah sebagian data film
// @Description Butuh permission movie:manage. Kirim hanya field yang ingin diubah, hapus sisanya dari contoh.
// @Tags film
// @Accept json
// @Produce json
// @Param id path string true "Id film" example(6ad56544b40373846866ed4a)
// @Param body body model.PatchMovieRequest true "Field yang diubah"
// @Security BearerAuth
// @Success 200 {object} model.SuccessResponse{data=model.Movie}
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: JSON rusak, format id salah, atau tidak ada data yang diubah"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: belum login, atau token salah atau kedaluwarsa"
// @Failure 403 {object} model.ErrorResponse "FORBIDDEN: tidak punya izin"
// @Failure 404 {object} model.ErrorResponse "NOT_FOUND: film atau genre tidak ditemukan"
// @Failure 415 {object} model.ErrorResponse "UNSUPPORTED_MEDIA_TYPE: Content-Type bukan application/json"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: aturan film dilanggar, rinciannya di fields"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /movies/{id} [patch]
func (s *MovieService) Patch(c *fiber.Ctx) error {
	var req model.PatchMovieRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}
	if isEmptyPatch(req) {
		return helper.BadRequest("tidak ada data yang diubah")
	}

	var genre *model.GenreSummary
	if req.GenreID != nil {
		found, err := s.findGenre(c.UserContext(), *req.GenreID)
		if err != nil {
			return err
		}
		genre = &found
	}
	return s.update(c, patchMovie(req, genre))
}

// Delete menangani DELETE /movies/:id.
//
// @Summary Hapus film
// @Description Butuh permission movie:manage. Film disembunyikan (soft delete), jadwal dan reservasi lama tetap ada.
// @Tags film
// @Produce json
// @Param id path string true "Id film" example(6ad56544b40373846866ed4a)
// @Security BearerAuth
// @Success 204 "Berhasil dihapus, tanpa isi"
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: format id salah"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: belum login, atau token salah atau kedaluwarsa"
// @Failure 403 {object} model.ErrorResponse "FORBIDDEN: tidak punya izin"
// @Failure 404 {object} model.ErrorResponse "NOT_FOUND: film tidak ditemukan atau sudah dihapus"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /movies/{id} [delete]
func (s *MovieService) Delete(c *fiber.Ctx) error {
	if err := s.movies.SoftDelete(c.UserContext(), c.Params("id")); err != nil {
		return movieError(err)
	}
	return helper.NoContent(c)
}

func (s *MovieService) update(c *fiber.Ctx, changes model.MovieChanges) error {
	ctx, id := c.UserContext(), c.Params("id")
	var before model.Movie
	if changes.Genre != nil {
		// Disimpan untuk mengembalikan film bila genrenya ternyata dihapus.
		var err error
		if before, err = s.movies.FindByID(ctx, id); err != nil {
			return movieError(err)
		}
	}

	movie, err := s.movies.Update(ctx, id, changes)
	if err != nil {
		return movieError(err)
	}
	if changes.Genre != nil {
		if movie, err = s.confirmGenre(ctx, movie); err != nil {
			return undoMovie(err, func() error { return s.restore(ctx, before, changes) })
		}
	}
	return helper.OK(c, "film berhasil diubah", movie)
}

// confirmGenre memeriksa ulang genre setelah film tersimpan. Genre bisa dihapus
// atau diganti nama di antara findGenre dan penyimpanan film. Pasangannya ada di
// GenreService.deleteIfUnused dan updateAndSync.
func (s *MovieService) confirmGenre(ctx context.Context, movie model.Movie) (model.Movie, error) {
	genre, err := syncGenreName(ctx, s.genres, s.movies, movie.Genre)
	if err != nil {
		return movie, err
	}
	movie.Genre.Name = genre.Name
	return movie, nil
}

// undoMovie membatalkan film yang genrenya gagal diperiksa ulang, lalu menjawab
// dengan penyebabnya. Film yang sudah dihapus orang lain tidak perlu dibatalkan.
func undoMovie(cause error, cancel func() error) error {
	if err := cancel(); err != nil && !errors.Is(err, repository.ErrNotFound) {
		return fmt.Errorf("membatalkan film: %w", err)
	}
	return genreRefError(cause)
}

// restore mengembalikan field film yang baru diubah. Nama genre lamanya ikut
// diselaraskan, karena bisa saja sudah diganti.
func (s *MovieService) restore(ctx context.Context, before model.Movie, changes model.MovieChanges) error {
	restored, err := s.movies.Update(ctx, before.ID, undoMovieChanges(before, changes))
	if err != nil {
		return err
	}
	_, err = s.confirmGenre(ctx, restored)
	return err
}

// findGenre menggantikan FOREIGN KEY, yang tidak ada di MongoDB.
func (s *MovieService) findGenre(ctx context.Context, id string) (model.GenreSummary, error) {
	genre, err := s.genres.FindByID(ctx, id)
	if err != nil {
		return model.GenreSummary{}, genreRefError(err)
	}
	return model.GenreSummary{ID: genre.ID, Name: genre.Name}, nil
}

// genreRefError dipakai untuk genre yang dirujuk film lewat genre_id.
func genreRefError(err error) error {
	return explain(err, "genre tidak ditemukan", "format genre_id tidak valid")
}

func movieError(err error) error {
	return explain(err, "film tidak ditemukan", "format id film tidak valid")
}

// explain memberi pesan yang lebih jelas pada error repository. Error lain
// diteruskan apa adanya dan akan menjadi 500.
func explain(err error, notFound, invalidID string) error {
	var result *helper.AppError
	switch {
	case errors.Is(err, repository.ErrNotFound):
		result = helper.NotFound(notFound)
	case errors.Is(err, repository.ErrInvalidID):
		result = helper.BadRequest(invalidID)
	default:
		return err
	}
	result.Err = err
	return result
}
