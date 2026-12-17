//go:build integration

package integration

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
)

func newGenres(t *testing.T) repository.GenreRepository {
	t.Helper()
	if err := testDB.Collection("genres").Drop(context.Background()); err != nil {
		t.Fatal(err)
	}
	genres := repository.NewGenreRepository(testDB)
	if err := genres.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	return genres
}

func createGenre(t *testing.T, genres repository.GenreRepository, name string) model.Genre {
	t.Helper()
	genre, err := genres.Create(context.Background(), name)
	if err != nil {
		t.Fatal(err)
	}
	return genre
}

func summary(genre model.Genre) model.GenreSummary {
	return model.GenreSummary{ID: genre.ID, Name: genre.Name}
}

// wantError memberi pesan yang jelas bila error-nya bukan yang diharapkan.
func wantError(t *testing.T, operation string, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Errorf("%s: dapat %v, ingin %v", operation, got, want)
	}
}

func TestGenreCreateDanUpdate(t *testing.T) {
	ctx := context.Background()
	genres := newGenres(t)
	komedi := createGenre(t, genres, "Komedi")
	createGenre(t, genres, "aksi")

	if found, err := genres.FindByID(ctx, komedi.ID); err != nil || found != komedi {
		t.Errorf("tersimpan %+v (%v), dikembalikan %+v", found, err, komedi)
	}

	_, err := genres.Create(ctx, "KOMEDI")
	wantError(t, "tambah nama ganda beda huruf", err, repository.ErrDuplicate)
	_, err = genres.Update(ctx, komedi.ID, "Aksi")
	wantError(t, "ganti ke nama genre lain", err, repository.ErrDuplicate)

	// Genre boleh mengubah huruf besar-kecil namanya sendiri.
	updated, err := genres.Update(ctx, komedi.ID, "KOMEDI")
	if err != nil || updated.Name != "KOMEDI" || updated.ID != komedi.ID {
		t.Errorf("ganti huruf nama sendiri: %+v, %v", updated, err)
	}

	list, err := genres.FindAll(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got := genreNames(list); !slices.Equal(got, []string{"aksi", "KOMEDI"}) {
		t.Errorf("urutan harus mengabaikan huruf besar-kecil, dapat %v", got)
	}
}

func genreNames(genres []model.Genre) []string {
	names := []string{}
	for _, genre := range genres {
		names = append(names, genre.Name)
	}
	return names
}

func TestGenreIDSalahDanTidakAda(t *testing.T) {
	ctx := context.Background()
	genres, movies := newGenres(t), newMovies(t)

	operations := map[string]func(id string) error{
		"FindByID":    func(id string) error { _, err := genres.FindByID(ctx, id); return err },
		"Update":      func(id string) error { _, err := genres.Update(ctx, id, "Baru"); return err },
		"BeginDelete": func(id string) error { return genres.BeginDelete(ctx, id) },
		"Delete":      func(id string) error { return genres.Delete(ctx, id) },
	}
	for name, operation := range operations {
		wantError(t, name+" id salah format", operation("bukan-id"), repository.ErrInvalidID)
		wantError(t, name+" tidak ada", operation(unknownID), repository.ErrNotFound)
	}

	wantError(t, "RevertDelete id salah format", genres.RevertDelete(ctx, "bukan-id"), repository.ErrInvalidID)
	wantError(t, "UpdateGenreName id salah format", movies.UpdateGenreName(ctx, "bukan-id", "Baru"), repository.ErrInvalidID)
	_, err := movies.ExistsByGenreID(ctx, "bukan-id")
	wantError(t, "ExistsByGenreID id salah format", err, repository.ErrInvalidID)
}

func TestGenreTandaHapus(t *testing.T) {
	ctx := context.Background()
	genres := newGenres(t)
	genre := createGenre(t, genres, "Aksi")

	wantError(t, "hapus tanpa tanda", genres.Delete(ctx, genre.ID), repository.ErrNotFound)

	if err := genres.BeginDelete(ctx, genre.ID); err != nil {
		t.Fatal(err)
	}
	_, err := genres.FindByID(ctx, genre.ID)
	wantError(t, "membaca genre yang sedang dihapus", err, repository.ErrNotFound)
	_, err = genres.Update(ctx, genre.ID, "Laga")
	wantError(t, "mengubah genre yang sedang dihapus", err, repository.ErrNotFound)
	wantError(t, "menghapus bersamaan", genres.BeginDelete(ctx, genre.ID), repository.ErrNotFound)
	if list, err := genres.FindAll(ctx); err != nil || len(list) != 0 {
		t.Errorf("genre yang sedang dihapus masih tampil: %v, %v", list, err)
	}

	if err := genres.RevertDelete(ctx, genre.ID); err != nil {
		t.Fatal(err)
	}
	if found, err := genres.FindByID(ctx, genre.ID); err != nil || found != genre {
		t.Errorf("setelah dibatalkan: %+v, %v", found, err)
	}

	if err := genres.BeginDelete(ctx, genre.ID); err != nil {
		t.Fatal(err)
	}
	if err := genres.Delete(ctx, genre.ID); err != nil {
		t.Fatal(err)
	}
	// Dokumennya benar-benar hilang, jadi namanya bisa dipakai lagi.
	createGenre(t, genres, "aksi")
}

// TestGenreTandaHapusKedaluwarsa meniru server yang mati setelah BeginDelete.
// Genre harus muncul lagi dan bisa dihapus ulang, bukan hilang selamanya.
func TestGenreTandaHapusKedaluwarsa(t *testing.T) {
	ctx := context.Background()
	genres := newGenres(t)
	genre := createGenre(t, genres, "Aksi")
	id, err := bson.ObjectIDFromHex(genre.ID)
	if err != nil {
		t.Fatal(err)
	}
	mark := func(age time.Duration) {
		t.Helper()
		_, err := testDB.Collection("genres").UpdateByID(ctx, id,
			bson.D{{Key: "$set", Value: bson.D{{Key: "deleting_at", Value: time.Now().UTC().Add(-age)}}}})
		if err != nil {
			t.Fatal(err)
		}
	}

	mark(50 * time.Second)
	_, err = genres.FindByID(ctx, genre.ID)
	wantError(t, "tanda masih berlaku", err, repository.ErrNotFound)

	mark(70 * time.Second)
	if found, err := genres.FindByID(ctx, genre.ID); err != nil || found != genre {
		t.Errorf("tanda kedaluwarsa: %+v, %v", found, err)
	}
	if list, err := genres.FindAll(ctx); err != nil || len(list) != 1 {
		t.Errorf("genre tidak muncul lagi di daftar: %v, %v", list, err)
	}
	// Penghapus yang terlambat tidak boleh menghapus, karena genre sudah bisa
	// dipakai film lagi.
	wantError(t, "hapus dengan tanda kedaluwarsa", genres.Delete(ctx, genre.ID), repository.ErrNotFound)

	if err := genres.BeginDelete(ctx, genre.ID); err != nil {
		t.Fatalf("hapus ulang: %v", err)
	}
	if err := genres.Delete(ctx, genre.ID); err != nil {
		t.Fatalf("hapus ulang: %v", err)
	}
}

func TestMovieNamaDanPemakaianGenre(t *testing.T) {
	ctx := context.Background()
	movies := newMovies(t)
	film := create(t, movies, "Film Aksi", action)
	other := create(t, movies, "Film Drama", drama)

	if err := movies.UpdateGenreName(ctx, action.ID, "Laga"); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{film.ID: "Laga", other.ID: drama.Name} {
		if found, err := movies.FindByID(ctx, id); err != nil || found.Genre.Name != want {
			t.Errorf("nama genre %q (%v), ingin %q", found.Genre.Name, err, want)
		}
	}

	inUse := func(want bool) {
		t.Helper()
		if got, err := movies.ExistsByGenreID(ctx, action.ID); err != nil || got != want {
			t.Errorf("genre dipakai film: %v (%v), ingin %v", got, err, want)
		}
	}
	inUse(true)
	if err := movies.SoftDelete(ctx, film.ID); err != nil {
		t.Fatal(err)
	}
	inUse(false)
}
