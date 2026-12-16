package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/helper"
)

type fakeGenreRepo struct {
	repository.GenreRepository
	genres   []model.Genre
	updated  model.Genre
	err      error
	beginErr error
	reverted bool
	deleted  bool
}

func (f *fakeGenreRepo) FindAll(context.Context) ([]model.Genre, error) {
	return f.genres, f.err
}

func (f *fakeGenreRepo) Update(_ context.Context, id, name string) (model.Genre, error) {
	if f.err != nil {
		return model.Genre{}, f.err
	}
	if f.updated.ID != "" {
		return f.updated, nil
	}
	return model.Genre{ID: id, Name: name}, nil
}

func (f *fakeGenreRepo) BeginDelete(context.Context, string) error {
	return f.beginErr
}

func (f *fakeGenreRepo) RevertDelete(context.Context, string) error {
	f.reverted = true
	return nil
}

func (f *fakeGenreRepo) Delete(context.Context, string) error {
	f.deleted = true
	return f.err
}

type fakeGenreMoviesRepo struct {
	repository.MovieRepository
	syncedID   string
	syncedName string
	syncErr    error
	inUse      bool
	existsErr  error
}

func (f *fakeGenreMoviesRepo) UpdateGenreName(_ context.Context, genreID, name string) error {
	f.syncedID = genreID
	f.syncedName = name
	return f.syncErr
}

func (f *fakeGenreMoviesRepo) ExistsByGenreID(context.Context, string) (bool, error) {
	return f.inUse, f.existsErr
}

func callGenreList(t *testing.T, repo repository.GenreRepository) (int, string) {
	t.Helper()
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	s := NewGenreService(repo, nil)
	app.Get("/genres", s.List)

	res, err := app.Test(httptest.NewRequest("GET", "/genres", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(raw)
}

func TestGenreList(t *testing.T) {
	createdAt := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)

	t.Run("sukses mengembalikan daftar genre", func(t *testing.T) {
		repo := &fakeGenreRepo{
			genres: []model.Genre{
				{ID: "64b7f0c2a1b2c3d4e5f60701", Name: "Aksi", CreatedAt: createdAt},
				{ID: "64b7f0c2a1b2c3d4e5f60702", Name: "Drama", CreatedAt: createdAt},
			},
		}
		status, body := callGenreList(t, repo)
		if status != fiber.StatusOK {
			t.Fatalf("dapat status %d %s, ingin 200", status, body)
		}

		var got struct {
			Success bool          `json:"success"`
			Message string        `json:"message"`
			Data    []model.Genre `json:"data"`
		}
		if err := json.Unmarshal([]byte(body), &got); err != nil {
			t.Fatalf("%v: %s", err, body)
		}
		if !got.Success || len(got.Data) != 2 || got.Data[0].Name != "Aksi" {
			t.Errorf("respons tidak sesuai: %+v", got)
		}
	})

	t.Run("daftar kosong menghasilkan array kosong bukan null", func(t *testing.T) {
		status, body := callGenreList(t, &fakeGenreRepo{})
		if status != fiber.StatusOK {
			t.Fatalf("dapat status %d %s, ingin 200", status, body)
		}
		if !strings.Contains(body, `"data":[]`) {
			t.Errorf("data harus array kosong [], dapat %s", body)
		}
	})

	t.Run("database gagal tidak membocorkan detail teknis", func(t *testing.T) {
		repo := &fakeGenreRepo{err: errors.New("dial tcp 127.0.0.1:27017: connection refused")}
		status, body := callGenreList(t, repo)
		if status != fiber.StatusInternalServerError {
			t.Fatalf("dapat status %d %s, ingin 500", status, body)
		}
		if !strings.Contains(body, helper.CodeInternal) {
			t.Errorf("kode error harus %s, dapat %s", helper.CodeInternal, body)
		}
		if strings.Contains(body, "27017") || strings.Contains(body, "connection refused") {
			t.Errorf("detail teknis bocor ke client: %s", body)
		}
	})
}

func TestGenreUpdateAndSync(t *testing.T) {
	t.Run("sukses memperbarui genre dan menyelaraskan ke film", func(t *testing.T) {
		movies := &fakeGenreMoviesRepo{}
		s := NewGenreService(&fakeGenreRepo{}, movies)
		got, err := s.updateAndSync(context.Background(), "64b7f0c2a1b2c3d4e5f60701", "Laga")
		if err != nil {
			t.Fatalf("tidak ingin error, dapat %v", err)
		}
		if got.Name != "Laga" || movies.syncedID != "64b7f0c2a1b2c3d4e5f60701" || movies.syncedName != "Laga" {
			t.Errorf("hasil tidak sesuai: got=%+v synced=(%s, %s)", got, movies.syncedID, movies.syncedName)
		}
	})

	t.Run("gagal update genre tidak memanggil sinkronisasi film", func(t *testing.T) {
		movies := &fakeGenreMoviesRepo{}
		s := NewGenreService(&fakeGenreRepo{err: repository.ErrDuplicate}, movies)
		if _, err := s.updateAndSync(context.Background(), "64b7f0c2a1b2c3d4e5f60701", "Laga"); !errors.Is(err, repository.ErrDuplicate) {
			t.Fatalf("ingin ErrDuplicate, dapat %v", err)
		}
		if movies.syncedID != "" {
			t.Errorf("sinkronisasi film seharusnya tidak dipanggil saat update gagal")
		}
	})
}

func TestGenreDeleteIfUnused(t *testing.T) {
	const id = "64b7f0c2a1b2c3d4e5f60701"

	t.Run("sukses menghapus genre yang tidak dipakai film", func(t *testing.T) {
		genres := &fakeGenreRepo{}
		movies := &fakeGenreMoviesRepo{inUse: false}
		s := NewGenreService(genres, movies)

		if err := s.deleteIfUnused(context.Background(), id); err != nil {
			t.Fatalf("tidak ingin error, dapat %v", err)
		}
		if !genres.deleted || genres.reverted {
			t.Errorf("status tidak sesuai: deleted=%v reverted=%v", genres.deleted, genres.reverted)
		}
	})

	t.Run("ditolak 409 GENRE_IN_USE dan dikembalikan jika masih dipakai film", func(t *testing.T) {
		genres := &fakeGenreRepo{}
		movies := &fakeGenreMoviesRepo{inUse: true}
		s := NewGenreService(genres, movies)

		err := s.deleteIfUnused(context.Background(), id)
		var appErr *helper.AppError
		if !errors.As(err, &appErr) || appErr.Status != fiber.StatusConflict || appErr.Code != helper.CodeGenreInUse {
			t.Fatalf("ingin 409 %s, dapat %v", helper.CodeGenreInUse, err)
		}
		if genres.deleted || !genres.reverted {
			t.Errorf("status tidak sesuai: deleted=%v reverted=%v", genres.deleted, genres.reverted)
		}
	})

	t.Run("gagal memeriksa film mengembalikan penanda hapus", func(t *testing.T) {
		genres := &fakeGenreRepo{}
		movies := &fakeGenreMoviesRepo{existsErr: errors.New("timeout")}
		s := NewGenreService(genres, movies)

		if err := s.deleteIfUnused(context.Background(), id); err == nil {
			t.Fatal("ingin error, dapat nil")
		}
		if genres.deleted || !genres.reverted {
			t.Errorf("status tidak sesuai: deleted=%v reverted=%v", genres.deleted, genres.reverted)
		}
	})

	t.Run("genre tidak ditemukan di BeginDelete tidak memanggil film maupun Delete", func(t *testing.T) {
		genres := &fakeGenreRepo{beginErr: repository.ErrNotFound}
		movies := &fakeGenreMoviesRepo{inUse: true}
		s := NewGenreService(genres, movies)

		if err := s.deleteIfUnused(context.Background(), id); !errors.Is(err, repository.ErrNotFound) {
			t.Fatalf("ingin ErrNotFound, dapat %v", err)
		}
		if genres.deleted || genres.reverted {
			t.Errorf("seharusnya tidak Delete maupun Revert saat BeginDelete gagal")
		}
	})
}
