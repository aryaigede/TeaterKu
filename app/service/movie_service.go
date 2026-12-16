package service

import (
	"context"
	"errors"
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
	location := strings.TrimRight(c.Path(), "/") + "/" + movie.ID
	return helper.Created(c, location, "film berhasil dibuat", movie)
}

// List menangani GET /movies.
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
func (s *MovieService) Detail(c *fiber.Ctx) error {
	movie, err := s.movies.FindByID(c.UserContext(), c.Params("id"))
	if err != nil {
		return movieError(err)
	}
	return helper.OK(c, "film berhasil diambil", movie)
}

// Replace menangani PUT /movies/:id.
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
func (s *MovieService) Delete(c *fiber.Ctx) error {
	if err := s.movies.SoftDelete(c.UserContext(), c.Params("id")); err != nil {
		return movieError(err)
	}
	return helper.NoContent(c)
}

func (s *MovieService) update(c *fiber.Ctx, changes model.MovieChanges) error {
	movie, err := s.movies.Update(c.UserContext(), c.Params("id"), changes)
	if err != nil {
		return movieError(err)
	}
	return helper.OK(c, "film berhasil diubah", movie)
}

// findGenre menggantikan FOREIGN KEY, yang tidak ada di MongoDB.
func (s *MovieService) findGenre(ctx context.Context, id string) (model.GenreSummary, error) {
	genre, err := s.genres.FindByID(ctx, id)
	if err != nil {
		return model.GenreSummary{}, explain(err, "genre tidak ditemukan", "format genre_id tidak valid")
	}
	return model.GenreSummary{ID: genre.ID, Name: genre.Name}, nil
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
