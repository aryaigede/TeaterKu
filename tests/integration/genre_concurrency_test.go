//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
)

// Setiap putaran mengirim request serentak, lalu memeriksa data akhirnya. Celah
// waktunya sempit, jadi satu putaran saja tidak cukup untuk menemukannya.
const rounds = 200

// genreMovieApp memasang service genre dan film tanpa middleware login, karena
// yang diuji adalah datanya.
type genreMovieApp struct {
	app    *fiber.App
	genres repository.GenreRepository
	movies repository.MovieRepository
}

func newGenreMovieApp(t *testing.T) genreMovieApp {
	t.Helper()
	a := genreMovieApp{genres: newGenres(t), movies: newMovies(t)}
	a.app = fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	genres := service.NewGenreService(a.genres, a.movies)
	movies := service.NewMovieService(a.movies, a.genres)
	a.app.Put("/genres/:id", genres.Replace)
	a.app.Delete("/genres/:id", genres.Delete)
	a.app.Post("/movies", movies.Create)
	a.app.Put("/movies/:id", movies.Replace)
	a.app.Patch("/movies/:id", movies.Patch)
	return a
}

type reply struct {
	status int
	movie  model.Movie
}

func (a genreMovieApp) send(t *testing.T, method, path, body string) reply {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := a.app.Test(req, -1)
	if err != nil {
		t.Error(err)
		return reply{}
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Error(err)
	}
	got := reply{status: res.StatusCode}
	if strings.HasPrefix(path, "/movies") && got.status < 300 {
		if err := json.Unmarshal(raw, &struct{ Data *model.Movie }{&got.movie}); err != nil {
			t.Error(err)
		}
	}
	if got.status >= 500 {
		t.Errorf("%s %s menjawab %d: %s", method, path, got.status, raw)
	}
	return got
}

func movieBody(title, genreID string) string {
	return fmt.Sprintf(`{"title":%q,"duration_minutes":100,"genre_id":%q}`, title, genreID)
}

// together menjalankan semua fungsi pada saat yang sama lalu menunggunya.
func together(functions ...func()) {
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, f := range functions {
		wg.Go(func() {
			<-start
			f()
		})
	}
	close(start)
	wg.Wait()
}

func TestHapusGenreSaatFilmDisimpan(t *testing.T) {
	ctx := context.Background()
	a := newGenreMovieApp(t)
	old := createGenre(t, a.genres, "Genre lama")

	deleted := 0
	for i := range rounds {
		genre := createGenre(t, a.genres, fmt.Sprintf("Genre %d", i))
		existing := create(t, a.movies, "Judul lama", summary(old))

		var remove, patched, replaced reply
		created := make([]reply, 2)
		functions := []func(){
			func() { remove = a.send(t, "DELETE", "/genres/"+genre.ID, "") },
		}
		for k := range created {
			functions = append(functions, func() { created[k] = a.send(t, "POST", "/movies", movieBody("Baru", genre.ID)) })
		}
		// Putaran genap menguji PATCH, putaran ganjil menguji PUT.
		if i%2 == 0 {
			functions = append(functions, func() {
				patched = a.send(t, "PATCH", "/movies/"+existing.ID, fmt.Sprintf(`{"title":"Judul baru","genre_id":%q}`, genre.ID))
			})
		} else {
			functions = append(functions, func() { replaced = a.send(t, "PUT", "/movies/"+existing.ID, movieBody("Judul baru", genre.ID)) })
		}
		together(functions...)

		_, err := a.genres.FindByID(ctx, genre.ID)
		gone := errors.Is(err, repository.ErrNotFound)
		if gone != (remove.status == 204) {
			t.Fatalf("putaran %d: hapus dijawab %d, tetapi genre hilang: %v", i, remove.status, gone)
		}
		inUse, err := a.movies.ExistsByGenreID(ctx, genre.ID)
		if err != nil {
			t.Fatal(err)
		}
		if gone && inUse {
			t.Fatalf("putaran %d: genre terhapus padahal masih dipakai film", i)
		}
		for _, film := range created {
			if gone && film.status == 201 {
				t.Fatalf("putaran %d: film dijawab 201 dengan genre yang sudah dihapus", i)
			}
		}

		// Perubahan film yang ditolak harus kembali seperti semula.
		film, err := a.movies.FindByID(ctx, existing.ID)
		if err != nil {
			t.Fatal(err)
		}
		if status := max(patched.status, replaced.status); status == 200 {
			if film.Title != "Judul baru" || film.Genre.ID != genre.ID {
				t.Fatalf("putaran %d: dijawab 200, tetapi tersimpan %+v", i, film)
			}
		} else if film.Title != "Judul lama" || film.Genre != summary(old) || film.PosterURL != existing.PosterURL {
			t.Fatalf("putaran %d: dijawab %d, tetapi film berubah menjadi %+v", i, status, film)
		}
		if gone {
			deleted++
		}
	}
	// Kalau salah satu pihak selalu menang, request-nya tidak benar-benar
	// serentak dan test ini tidak membuktikan apa pun.
	if deleted == 0 || deleted == rounds {
		t.Errorf("genre terhapus di %d dari %d putaran, jadi tidak ada persaingan", deleted, rounds)
	}
	t.Logf("genre terhapus di %d dari %d putaran", deleted, rounds)
}

func TestGantiNamaGenreSaatFilmDisimpan(t *testing.T) {
	ctx := context.Background()
	a := newGenreMovieApp(t)
	for i := range rounds {
		genre := createGenre(t, a.genres, fmt.Sprintf("Genre %d", i))
		other := createGenre(t, a.genres, fmt.Sprintf("Lain %d", i))
		existing := create(t, a.movies, "Lama", summary(other))
		ids := []string{existing.ID, "", ""}

		rename := func(name string) func() {
			return func() {
				if got := a.send(t, "PUT", "/genres/"+genre.ID, fmt.Sprintf(`{"name":%q}`, name)); got.status != 200 {
					t.Errorf("ganti nama dijawab %d", got.status)
				}
			}
		}
		post := func(k int) func() {
			return func() { ids[k] = a.send(t, "POST", "/movies", movieBody("Baru", genre.ID)).movie.ID }
		}
		together(
			rename(fmt.Sprintf("Baru %d", i)), rename(fmt.Sprintf("Baru lagi %d", i)), post(1), post(2),
			func() { a.send(t, "PATCH", "/movies/"+existing.ID, fmt.Sprintf(`{"genre_id":%q}`, genre.ID)) },
		)

		latest, err := a.genres.FindByID(ctx, genre.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range ids {
			film, err := a.movies.FindByID(ctx, id)
			if err != nil {
				t.Fatal(err)
			}
			if film.Genre != summary(latest) {
				t.Fatalf("putaran %d: genre di film %+v, seharusnya %+v", i, film.Genre, summary(latest))
			}
		}
	}
}
