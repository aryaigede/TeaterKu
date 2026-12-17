package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/helper"
)

// fakeMovies mencatat data yang diterima dan mengembalikan hasil yang diatur
// test. Method yang tidak dipakai akan panic lewat interface yang nil.
type fakeMovies struct {
	repository.MovieRepository
	err     error
	list    []model.Movie
	hasMore bool

	before  model.Movie // film sebelum diubah
	undoErr error       // hasil SoftDelete dan Update kedua

	created *model.Movie
	changes *model.MovieChanges
	updates []model.MovieChanges
	filter  *model.MovieFilter
	deleted bool
	synced  []string
}

func (f *fakeMovies) Create(_ context.Context, movie model.Movie) (model.Movie, error) {
	received := movie
	f.created = &received
	movie.ID = "film-1"
	return movie, f.err
}

func (f *fakeMovies) FindByID(context.Context, string) (model.Movie, error) {
	movie := f.before
	movie.ID = "film-1"
	return movie, f.err
}

func (f *fakeMovies) FindAll(_ context.Context, filter model.MovieFilter) ([]model.Movie, bool, error) {
	// Teks dari Fiber hanya berlaku selama request, jadi disalin.
	filter.Search = strings.Clone(filter.Search)
	f.filter = &filter
	return f.list, f.hasMore, f.err
}

func (f *fakeMovies) Update(_ context.Context, _ string, changes model.MovieChanges) (model.Movie, error) {
	f.changes = &changes
	f.updates = append(f.updates, changes)
	if len(f.updates) > 1 && f.undoErr != nil {
		return model.Movie{}, f.undoErr
	}
	movie := model.Movie{ID: "film-1"}
	if changes.Genre != nil {
		movie.Genre = *changes.Genre
	}
	return movie, f.err
}

func (f *fakeMovies) SoftDelete(context.Context, string) error {
	f.deleted = true
	if f.undoErr != nil {
		return f.undoErr
	}
	return f.err
}

func (f *fakeMovies) UpdateGenreName(_ context.Context, _, name string) error {
	f.synced = append(f.synced, name)
	return nil
}

type fakeGenres struct {
	repository.GenreRepository
}

func (fakeGenres) FindByID(_ context.Context, id string) (model.Genre, error) {
	switch id {
	case "genre-1":
		return model.Genre{ID: "genre-1", Name: "Aksi"}, nil
	case "rusak":
		return model.Genre{}, repository.ErrInvalidID
	default:
		return model.Genre{}, repository.ErrNotFound
	}
}

// changingGenres meniru genre yang berubah setelah film disimpan: pembacaan
// pertama memberi "Aksi", pembacaan berikutnya memberi name atau err.
type changingGenres struct {
	repository.GenreRepository
	name  string
	err   error
	reads int
}

func (g *changingGenres) FindByID(_ context.Context, id string) (model.Genre, error) {
	g.reads++
	switch {
	case id != "genre-1":
		return model.Genre{ID: id, Name: "Genre lama"}, nil
	case g.reads == 1:
		return model.Genre{ID: id, Name: "Aksi"}, nil
	default:
		return model.Genre{ID: id, Name: g.name}, g.err
	}
}

type response struct {
	status   int
	location string
	body     string
	model.ErrorResponse
	Meta model.Meta `json:"meta"`
}

func call(t *testing.T, movies *fakeMovies, method, path, body string) response {
	t.Helper()
	return callWith(t, movies, fakeGenres{}, method, path, body)
}

func callWith(t *testing.T, movies *fakeMovies, genres repository.GenreRepository, method, path, body string) response {
	t.Helper()
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	s := NewMovieService(movies, genres)
	app.Get("/movies", s.List)
	app.Post("/movies", s.Create)
	app.Get("/movies/:id", s.Detail)
	app.Put("/movies/:id", s.Replace)
	app.Patch("/movies/:id", s.Patch)
	app.Delete("/movies/:id", s.Delete)

	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	got := response{status: res.StatusCode, location: res.Header.Get("Location"), body: string(raw)}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("%v: %s", err, raw)
		}
	}
	return got
}

func TestMovieStatus(t *testing.T) {
	const valid = `{"title":"Film","duration_minutes":120,"genre_id":"genre-1"}`
	const missingGenre = `{"title":"Film","duration_minutes":120,"genre_id":"lain"}`
	const brokenGenre = `{"title":"Film","duration_minutes":120,"genre_id":"rusak"}`
	unknown := errors.New("koneksi putus ke 10.0.0.5")

	tests := []struct {
		name, method, path, body string
		repoErr                  error
		status                   int
		message                  string
	}{
		{"POST valid", "POST", "/movies", valid, nil, 201, "film berhasil dibuat"},
		{"POST genre tidak ada", "POST", "/movies", missingGenre, nil, 404, "genre tidak ditemukan"},
		{"POST genre salah format", "POST", "/movies", brokenGenre, nil, 400, "format genre_id tidak valid"},
		{"POST melanggar aturan", "POST", "/movies", `{}`, nil, 422, "validasi gagal"},
		{"POST JSON rusak", "POST", "/movies", `{`, nil, 400, "isi request tidak valid, periksa format JSON"},
		{"POST database gagal", "POST", "/movies", valid, unknown, 500, "terjadi kesalahan pada server"},

		{"GET detail", "GET", "/movies/1", "", nil, 200, "film berhasil diambil"},
		{"GET tidak ada", "GET", "/movies/1", "", repository.ErrNotFound, 404, "film tidak ditemukan"},
		{"GET id salah", "GET", "/movies/1", "", repository.ErrInvalidID, 400, "format id film tidak valid"},

		{"daftar", "GET", "/movies", "", nil, 200, "daftar film berhasil diambil"},
		{"daftar limit bukan angka", "GET", "/movies?limit=abc", "", nil, 400, "limit harus berupa angka"},
		{"daftar limit di luar batas", "GET", "/movies?limit=0", "", nil, 422, "validasi gagal"},
		{"daftar cursor salah", "GET", "/movies?before=x", "", repository.ErrInvalidID, 400, "format genre_id atau before tidak valid"},

		{"PUT valid", "PUT", "/movies/1", valid, nil, 200, "film berhasil diubah"},
		{"PUT tidak lengkap", "PUT", "/movies/1", `{"title":"Film"}`, nil, 422, "validasi gagal"},
		{"PUT genre tidak ada", "PUT", "/movies/1", missingGenre, nil, 404, "genre tidak ditemukan"},
		{"PUT film tidak ada", "PUT", "/movies/1", valid, repository.ErrNotFound, 404, "film tidak ditemukan"},

		{"PATCH valid", "PATCH", "/movies/1", `{"title":"Baru"}`, nil, 200, "film berhasil diubah"},
		{"PATCH kosong", "PATCH", "/movies/1", `{}`, nil, 400, "tidak ada data yang diubah"},
		{"PATCH field tidak dikenal", "PATCH", "/movies/1", `{"judul":"Baru"}`, nil, 400, "tidak ada data yang diubah"},
		{"PATCH genre tidak ada", "PATCH", "/movies/1", `{"genre_id":"lain"}`, nil, 404, "genre tidak ditemukan"},

		{"DELETE valid", "DELETE", "/movies/1", "", nil, 204, ""},
		{"DELETE tidak ada", "DELETE", "/movies/1", "", repository.ErrNotFound, 404, "film tidak ditemukan"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := call(t, &fakeMovies{err: tt.repoErr}, tt.method, tt.path, tt.body)
			if got.status != tt.status || got.Message != tt.message {
				t.Errorf("dapat %d %q, ingin %d %q", got.status, got.Message, tt.status, tt.message)
			}
			if (got.status == 422) != (len(got.Fields) > 0) {
				t.Errorf("fields hanya untuk 422: %s", got.body)
			}
			if strings.Contains(got.body, "10.0.0.5") {
				t.Errorf("detail teknis bocor: %s", got.body)
			}
		})
	}
}

func TestMovieCreateMenyimpanDataRapi(t *testing.T) {
	movies := &fakeMovies{}
	got := call(t, movies, "POST", "/movies/", `{"title":"  Film ","description":" isi ","duration_minutes":120,"genre_id":"genre-1"}`)

	want := model.Movie{Title: "Film", Description: "isi", DurationMinutes: 120, Genre: model.GenreSummary{ID: "genre-1", Name: "Aksi"}}
	if movies.created == nil || *movies.created != want {
		t.Errorf("disimpan %+v, ingin %+v", movies.created, want)
	}
	if got.location != "/movies/film-1" {
		t.Errorf("Location salah: %q", got.location)
	}
}

func TestMoviePutMengosongkanPatchMembiarkan(t *testing.T) {
	movies := &fakeMovies{}
	call(t, movies, "PUT", "/movies/1", `{"title":"Film","duration_minutes":120,"genre_id":"genre-1"}`)
	if c := movies.changes; c == nil || c.Description == nil || *c.Description != "" || c.PosterURL == nil || *c.PosterURL != "" {
		t.Errorf("PUT harus mengosongkan field yang tidak dikirim: %+v", c)
	}

	call(t, movies, "PATCH", "/movies/1", `{"title":" Baru "}`)
	c := movies.changes
	if c.Title == nil || *c.Title != "Baru" {
		t.Errorf("PATCH harus merapikan title: %+v", c)
	}
	if c.Description != nil || c.PosterURL != nil || c.DurationMinutes != nil || c.Genre != nil {
		t.Errorf("PATCH harus membiarkan field yang tidak dikirim: %+v", c)
	}
}

func TestMovieListMeta(t *testing.T) {
	page := []model.Movie{{ID: "b"}, {ID: "a"}}

	movies := &fakeMovies{list: page, hasMore: true}
	got := call(t, movies, "GET", "/movies?limit=2&search=%20laskar%20", "")
	if want := (model.Meta{Limit: 2, HasMore: true, NextBefore: "a"}); got.Meta != want {
		t.Errorf("dapat %+v, ingin %+v", got.Meta, want)
	}
	if movies.filter.Search != "laskar" {
		t.Errorf("kata kunci harus dirapikan, dapat %q", movies.filter.Search)
	}

	got = call(t, &fakeMovies{list: page}, "GET", "/movies", "")
	if want := (model.Meta{Limit: defaultMovieLimit}); got.Meta != want {
		t.Errorf("halaman terakhir: dapat %+v, ingin %+v", got.Meta, want)
	}
}

const movieWithGenre = `{"title":"Baru","duration_minutes":90,"genre_id":"genre-1"}`

// Genre bisa dihapus tepat setelah findGenre. Film yang telanjur tersimpan harus
// dibatalkan, supaya tidak menunjuk genre yang sudah tidak ada.
func TestMovieDibatalkanBilaGenreDihapus(t *testing.T) {
	before := model.Movie{
		Title: "Lama", Description: "isi lama", PosterURL: "https://example.com/lama.jpg",
		DurationMinutes: 120, Genre: model.GenreSummary{ID: "genre-lama", Name: "Genre lama"},
	}
	unknown := errors.New("koneksi putus ke 10.0.0.5")

	tests := []struct {
		name     string
		genreErr error
		undoErr  error
		status   int
		message  string
	}{
		{"genre dihapus", repository.ErrNotFound, nil, 404, "genre tidak ditemukan"},
		{"genre gagal dibaca ulang", unknown, nil, 500, "terjadi kesalahan pada server"},
		{"film sudah dihapus orang lain", repository.ErrNotFound, repository.ErrNotFound, 404, "genre tidak ditemukan"},
		{"pembatalan gagal", repository.ErrNotFound, unknown, 500, "terjadi kesalahan pada server"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			send := func(method, path, body string) *fakeMovies {
				t.Helper()
				movies := &fakeMovies{before: before, undoErr: tt.undoErr}
				got := callWith(t, movies, &changingGenres{err: tt.genreErr}, method, path, body)
				if got.status != tt.status || got.Message != tt.message {
					t.Errorf("%s dijawab %d %q, ingin %d %q", method, got.status, got.Message, tt.status, tt.message)
				}
				if strings.Contains(got.body, "10.0.0.5") {
					t.Errorf("detail teknis bocor: %s", got.body)
				}
				return movies
			}

			if movies := send("POST", "/movies", movieWithGenre); !movies.deleted {
				t.Error("film baru tidak dibatalkan")
			}

			movies := send("PUT", "/movies/1", movieWithGenre)
			if len(movies.updates) != 2 {
				t.Fatalf("PUT harus dibatalkan dengan satu perubahan lagi, dapat %d", len(movies.updates))
			}
			undo := movies.updates[1]
			if undo.Description == nil || undo.PosterURL == nil || undo.DurationMinutes == nil {
				t.Fatalf("PUT harus mengembalikan semua field: %+v", undo)
			}
			if *undo.Title != before.Title || *undo.Description != before.Description || *undo.PosterURL != before.PosterURL ||
				*undo.DurationMinutes != before.DurationMinutes || *undo.Genre != before.Genre {
				t.Errorf("PUT tidak kembali ke nilai lama: %+v", undo)
			}

			movies = send("PATCH", "/movies/1", `{"title":"Baru","genre_id":"genre-1"}`)
			if len(movies.updates) != 2 {
				t.Fatalf("PATCH harus dibatalkan dengan satu perubahan lagi, dapat %d", len(movies.updates))
			}
			undo = movies.updates[1]
			if undo.Title == nil || *undo.Title != before.Title || undo.Genre == nil || *undo.Genre != before.Genre {
				t.Errorf("PATCH tidak kembali ke nilai lama: %+v", undo)
			}
			if undo.Description != nil || undo.PosterURL != nil || undo.DurationMinutes != nil {
				t.Errorf("field yang tidak diubah PATCH ikut ditulis: %+v", undo)
			}
		})
	}
}

func TestMovieMengikutiNamaGenreTerbaru(t *testing.T) {
	for _, tt := range []struct{ method, path string }{{"POST", "/movies"}, {"PUT", "/movies/1"}, {"PATCH", "/movies/1"}} {
		t.Run(tt.method, func(t *testing.T) {
			movies := &fakeMovies{}
			got := callWith(t, movies, &changingGenres{name: "Laga"}, tt.method, tt.path, movieWithGenre)
			if got.status >= 300 || !strings.Contains(got.body, `"name":"Laga"`) {
				t.Errorf("respons harus memuat nama terbaru: %d %s", got.status, got.body)
			}
			if !slices.Equal(movies.synced, []string{"Laga"}) {
				t.Errorf("nama yang ditulis ke film: %v", movies.synced)
			}
			if movies.deleted || len(movies.updates) > 1 {
				t.Error("film tidak boleh dibatalkan hanya karena nama genre berubah")
			}
		})
	}
}

func TestMoviePatchTanpaGenreTidakMembacaGenre(t *testing.T) {
	genres := &changingGenres{}
	if got := callWith(t, &fakeMovies{}, genres, "PATCH", "/movies/1", `{"title":"Baru"}`); got.status != 200 || genres.reads != 0 {
		t.Errorf("dijawab %d, genre dibaca %d kali", got.status, genres.reads)
	}
}
