//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
)

const unknownID = "000000000000000000000000"

var (
	action = model.GenreSummary{ID: "6b2228b1ca9b257ba5667281", Name: "Aksi"}
	drama  = model.GenreSummary{ID: "6b2228b1ca9b257ba5667282", Name: "Drama"}
)

func ptr[T any](value T) *T { return &value }

func newMovies(t *testing.T) repository.MovieRepository {
	t.Helper()
	if err := testDB.Collection("movies").Drop(context.Background()); err != nil {
		t.Fatal(err)
	}
	movies := repository.NewMovieRepository(testDB)
	// Dua kali, karena EnsureIndexes dipanggil setiap aplikasi menyala.
	for range 2 {
		if err := movies.EnsureIndexes(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	return movies
}

func create(t *testing.T, movies repository.MovieRepository, title string, genre model.GenreSummary) model.Movie {
	t.Helper()
	movie, err := movies.Create(context.Background(), model.Movie{
		Title: title, Description: "deskripsi", PosterURL: "https://example.com/a.jpg",
		DurationMinutes: 120, Genre: genre,
	})
	if err != nil {
		t.Fatal(err)
	}
	return movie
}

func titles(movies []model.Movie) []string {
	result := []string{}
	for _, movie := range movies {
		result = append(result, movie.Title)
	}
	return result
}

func TestMovieCreateDanFindByID(t *testing.T) {
	movies := newMovies(t)
	created := create(t, movies, "Film", action)

	found, err := movies.FindByID(context.Background(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Membandingkan seluruh isi, termasuk waktu: kalau waktu tidak dibulatkan ke
	// milidetik, hasil Create akan berbeda dari yang tersimpan.
	if found != created {
		t.Errorf("tersimpan %+v, dikembalikan %+v", found, created)
	}
}

func TestMovieTerhapusTidakTerbaca(t *testing.T) {
	ctx := context.Background()
	movies := newMovies(t)
	movie := create(t, movies, "Film", action)

	if err := movies.SoftDelete(ctx, movie.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := movies.FindByID(ctx, movie.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("FindByID: ingin ErrNotFound, dapat %v", err)
	}
	if _, err := movies.Update(ctx, movie.ID, model.MovieChanges{Title: ptr("Baru")}); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("Update: ingin ErrNotFound, dapat %v", err)
	}
	if err := movies.SoftDelete(ctx, movie.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("SoftDelete kedua: ingin ErrNotFound, dapat %v", err)
	}
	if list, _, err := movies.FindAll(ctx, model.MovieFilter{Limit: 10}); err != nil || len(list) != 0 {
		t.Errorf("FindAll: ingin kosong, dapat %v %v", titles(list), err)
	}

	// Soft delete: dokumennya tetap ada di koleksi.
	if count, err := testDB.Collection("movies").CountDocuments(ctx, bson.D{}); err != nil || count != 1 {
		t.Errorf("dokumen harus tetap tersimpan, jumlah %d, error %v", count, err)
	}
}

func TestIDSalah(t *testing.T) {
	ctx := context.Background()
	movies := newMovies(t)
	genres := repository.NewGenreRepository(testDB)

	operations := map[string]func(id string) error{
		"movie FindByID":   func(id string) error { _, err := movies.FindByID(ctx, id); return err },
		"movie Update":     func(id string) error { _, err := movies.Update(ctx, id, model.MovieChanges{}); return err },
		"movie SoftDelete": func(id string) error { return movies.SoftDelete(ctx, id) },
		"genre FindByID":   func(id string) error { _, err := genres.FindByID(ctx, id); return err },
	}
	for name, operation := range operations {
		for _, id := range []string{"", "abc", "zzzzzzzzzzzzzzzzzzzzzzzz", unknownID + "0"} {
			if err := operation(id); !errors.Is(err, repository.ErrInvalidID) {
				t.Errorf("%s(%q): ingin ErrInvalidID, dapat %v", name, id, err)
			}
		}
		if err := operation(unknownID); !errors.Is(err, repository.ErrNotFound) {
			t.Errorf("%s(id tidak ada): ingin ErrNotFound, dapat %v", name, err)
		}
	}

	invalid := model.GenreSummary{ID: "abc"}
	if _, err := movies.Create(ctx, model.Movie{Genre: invalid}); !errors.Is(err, repository.ErrInvalidID) {
		t.Errorf("Create dengan genre salah: dapat %v", err)
	}
	if _, err := movies.Update(ctx, unknownID, model.MovieChanges{Genre: &invalid}); !errors.Is(err, repository.ErrInvalidID) {
		t.Errorf("Update dengan genre salah: dapat %v", err)
	}
	for _, filter := range []model.MovieFilter{{GenreID: "abc", Limit: 1}, {Before: "abc", Limit: 1}} {
		if _, _, err := movies.FindAll(ctx, filter); !errors.Is(err, repository.ErrInvalidID) {
			t.Errorf("FindAll %+v: ingin ErrInvalidID, dapat %v", filter, err)
		}
	}
}

func TestMoviePencarian(t *testing.T) {
	movies := newMovies(t)
	create(t, movies, "Avatar (2009)", action)
	create(t, movies, "Laskar Pelangi", drama)
	create(t, movies, "100% Cinta", drama)

	tests := []struct {
		name   string
		filter model.MovieFilter
		want   []string
	}{
		{"tanpa syarat, terbaru dulu", model.MovieFilter{}, []string{"100% Cinta", "Laskar Pelangi", "Avatar (2009)"}},
		{"huruf besar kecil diabaikan", model.MovieFilter{Search: "LASKAR"}, []string{"Laskar Pelangi"}},
		{"potongan kata", model.MovieFilter{Search: "ata"}, []string{"Avatar (2009)"}},
		{"kurung buka", model.MovieFilter{Search: "("}, []string{"Avatar (2009)"}},
		{"regex dianggap teks", model.MovieFilter{Search: ".*"}, []string{}},
		{"kurung siku", model.MovieFilter{Search: "["}, []string{}},
		{"byte nol", model.MovieFilter{Search: "a\x00"}, []string{}},
		{"UTF-8 rusak", model.MovieFilter{Search: "\xff"}, []string{}},
		{"menurut genre", model.MovieFilter{GenreID: drama.ID}, []string{"100% Cinta", "Laskar Pelangi"}},
		{"genre dan kata kunci", model.MovieFilter{GenreID: drama.ID, Search: "cinta"}, []string{"100% Cinta"}},
		{"genre tidak ada", model.MovieFilter{GenreID: unknownID}, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filter.Limit = 10
			list, hasMore, err := movies.FindAll(context.Background(), tt.filter)
			if err != nil {
				t.Fatal(err)
			}
			if got := titles(list); !slices.Equal(got, tt.want) || hasMore {
				t.Errorf("dapat %v (hasMore %v), ingin %v", got, hasMore, tt.want)
			}
		})
	}
}

func TestMovieHalaman(t *testing.T) {
	ctx := context.Background()
	movies := newMovies(t)
	for i := 1; i <= 5; i++ {
		create(t, movies, fmt.Sprint(i), action)
	}

	first, hasMore, err := movies.FindAll(ctx, model.MovieFilter{Limit: 2})
	if err != nil || !hasMore || !slices.Equal(titles(first), []string{"5", "4"}) {
		t.Fatalf("halaman 1: %v %v %v", titles(first), hasMore, err)
	}
	// Film baru di antara dua halaman tidak boleh menggeser isi halaman kedua.
	create(t, movies, "6", action)

	second, hasMore, err := movies.FindAll(ctx, model.MovieFilter{Limit: 2, Before: first[1].ID})
	if err != nil || !hasMore || !slices.Equal(titles(second), []string{"3", "2"}) {
		t.Fatalf("halaman 2: %v %v %v", titles(second), hasMore, err)
	}
	last, hasMore, err := movies.FindAll(ctx, model.MovieFilter{Limit: 1, Before: second[1].ID})
	if err != nil || hasMore || !slices.Equal(titles(last), []string{"1"}) {
		t.Fatalf("halaman terakhir yang pas: %v %v %v", titles(last), hasMore, err)
	}
}

func TestMovieUpdateHanyaFieldYangDiisi(t *testing.T) {
	movies := newMovies(t)
	before := create(t, movies, "Film", action)

	after, err := movies.Update(context.Background(), before.ID, model.MovieChanges{Description: ptr(""), Genre: &drama})
	if err != nil {
		t.Fatal(err)
	}
	if after.UpdatedAt.Before(before.UpdatedAt) {
		t.Error("updated_at tidak boleh mundur")
	}
	want := before
	want.Description, want.Genre, want.UpdatedAt = "", drama, after.UpdatedAt
	if after != want {
		t.Errorf("dapat %+v, ingin %+v", after, want)
	}
}

func TestMovieUpdateSerentakTidakSalingMenimpa(t *testing.T) {
	ctx := context.Background()
	movies := newMovies(t)
	for range 50 {
		movie := create(t, movies, "Lama", action)
		changes := []model.MovieChanges{{Title: ptr("Baru")}, {DurationMinutes: ptr(90)}}
		errs := make([]error, len(changes))

		var wg sync.WaitGroup
		for i, change := range changes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, errs[i] = movies.Update(ctx, movie.ID, change)
			}()
		}
		wg.Wait()
		if err := errors.Join(errs...); err != nil {
			t.Fatal(err)
		}

		got, err := movies.FindByID(ctx, movie.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Title != "Baru" || got.DurationMinutes != 90 {
			t.Fatalf("salah satu perubahan hilang: %+v", got)
		}
	}
}

func TestGenreFindByID(t *testing.T) {
	ctx := context.Background()
	if err := testDB.Collection("genres").Drop(ctx); err != nil {
		t.Fatal(err)
	}
	genres := repository.NewGenreRepository(testDB)
	if err := genres.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := genres.EnsureExists(ctx, "Aksi"); err != nil {
		t.Fatal(err)
	}
	var stored struct {
		ID bson.ObjectID `bson:"_id"`
	}
	if err := testDB.Collection("genres").FindOne(ctx, bson.D{}).Decode(&stored); err != nil {
		t.Fatal(err)
	}

	genre, err := genres.FindByID(ctx, stored.ID.Hex())
	if err != nil || genre.ID != stored.ID.Hex() || genre.Name != "Aksi" || genre.CreatedAt.IsZero() {
		t.Errorf("dapat %+v, error %v", genre, err)
	}
}
