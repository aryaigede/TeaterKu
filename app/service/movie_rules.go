package service

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/helper"
)

const (
	defaultMovieLimit = 10
	maxMovieLimit     = 100
)

// parseMovieLimit membaca jumlah film per halaman. Nilai yang bukan angka adalah
// format yang salah (400), sedangkan angka di luar batas melanggar aturan (422).
func parseMovieLimit(raw string) (int, error) {
	if raw == "" {
		return defaultMovieLimit, nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil && !errors.Is(err, strconv.ErrRange) {
		return 0, helper.BadRequest("limit harus berupa angka")
	}
	if err != nil || limit < 1 || limit > maxMovieLimit {
		return 0, helper.ValidationFailed(map[string]string{
			"limit": fmt.Sprintf("harus antara 1 dan %d", maxMovieLimit),
		})
	}
	return limit, nil
}

// newMovie menyusun film baru dari request. Genre berasal dari database, bukan
// dari client, supaya namanya pasti benar.
func newMovie(req model.MovieRequest, genre model.GenreSummary) model.Movie {
	return model.Movie{
		Title:           strings.TrimSpace(req.Title),
		Description:     strings.TrimSpace(req.Description),
		PosterURL:       req.PosterURL,
		DurationMinutes: req.DurationMinutes,
		Genre:           genre,
	}
}

// replaceMovie mengisi semua field, sehingga field opsional yang tidak dikirim
// pada PUT ikut dikosongkan.
func replaceMovie(req model.MovieRequest, genre model.GenreSummary) model.MovieChanges {
	movie := newMovie(req, genre)
	return model.MovieChanges{
		Title:           &movie.Title,
		Description:     &movie.Description,
		PosterURL:       &movie.PosterURL,
		DurationMinutes: &movie.DurationMinutes,
		Genre:           &movie.Genre,
	}
}

// patchMovie hanya mengisi field yang dikirim. genre nil berarti genre tidak
// diubah.
func patchMovie(req model.PatchMovieRequest, genre *model.GenreSummary) model.MovieChanges {
	return model.MovieChanges{
		Title:           trimOptional(req.Title),
		Description:     trimOptional(req.Description),
		PosterURL:       req.PosterURL,
		DurationMinutes: req.DurationMinutes,
		Genre:           genre,
	}
}

// undoMovieChanges mengembalikan field yang baru diubah ke nilai lamanya. Field
// lain dibiarkan, supaya perubahan dari request lain tidak ikut hilang.
func undoMovieChanges(before model.Movie, changes model.MovieChanges) model.MovieChanges {
	var undo model.MovieChanges
	if changes.Title != nil {
		undo.Title = &before.Title
	}
	if changes.Description != nil {
		undo.Description = &before.Description
	}
	if changes.PosterURL != nil {
		undo.PosterURL = &before.PosterURL
	}
	if changes.DurationMinutes != nil {
		undo.DurationMinutes = &before.DurationMinutes
	}
	if changes.Genre != nil {
		undo.Genre = &before.Genre
	}
	return undo
}

// isEmptyPatch bernilai true bila tidak ada satu pun field yang dikenal.
func isEmptyPatch(req model.PatchMovieRequest) bool {
	return req == model.PatchMovieRequest{}
}

func trimOptional(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}
