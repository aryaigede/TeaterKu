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
	genres      []model.Genre
	created     model.Genre
	createdName string
	updated     model.Genre
	renamed     []string // nama yang dibaca FindByID, satu per pemanggilan
	err         error
	findErr     error
	beginErr    error
	revertErr   error
	reverted    bool
	deleted     bool
}

func (f *fakeGenreRepo) FindAll(context.Context) ([]model.Genre, error) {
	return f.genres, f.err
}

func (f *fakeGenreRepo) Create(_ context.Context, name string) (model.Genre, error) {
	f.createdName = name
	if f.err != nil {
		return model.Genre{}, f.err
	}
	if f.created.ID != "" {
		return f.created, nil
	}
	return model.Genre{ID: "genre-1", Name: name}, nil
}

func (f *fakeGenreRepo) Update(_ context.Context, id, name string) (model.Genre, error) {
	if f.err != nil {
		return model.Genre{}, f.err
	}
	if f.updated.ID == "" {
		f.updated = model.Genre{ID: id, Name: name}
	}
	return f.updated, nil
}

func (f *fakeGenreRepo) FindByID(context.Context, string) (model.Genre, error) {
	genre := f.updated
	if len(f.renamed) > 0 {
		genre.Name, f.renamed = f.renamed[0], f.renamed[1:]
	}
	return genre, f.findErr
}

func (f *fakeGenreRepo) BeginDelete(context.Context, string) error {
	return f.beginErr
}

func (f *fakeGenreRepo) RevertDelete(context.Context, string) error {
	f.reverted = true
	return f.revertErr
}

func (f *fakeGenreRepo) Delete(context.Context, string) error {
	f.deleted = true
	return f.err
}

type fakeGenreMoviesRepo struct {
	repository.MovieRepository
	syncedID   string
	syncedName string
	syncCount  int
	syncErr    error
	inUse      bool
	existsErr  error
}

func (f *fakeGenreMoviesRepo) UpdateGenreName(_ context.Context, genreID, name string) error {
	f.syncedID = genreID
	f.syncedName = name
	f.syncCount++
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

	t.Run("nama yang diganti orang lain ikut diselaraskan", func(t *testing.T) {
		movies := &fakeGenreMoviesRepo{}
		s := NewGenreService(&fakeGenreRepo{renamed: []string{"Drama", "Horor", "Horor"}}, movies)
		got, err := s.updateAndSync(context.Background(), "64b7f0c2a1b2c3d4e5f60701", "Laga")
		if err != nil || got.Name != "Horor" {
			t.Fatalf("ingin nama terbaru Horor, dapat %+v, %v", got, err)
		}
		if movies.syncedName != "Horor" || movies.syncCount != 3 {
			t.Errorf("nama terakhir di film %q setelah %d kali", movies.syncedName, movies.syncCount)
		}
	})

	t.Run("genre yang dihapus sesudahnya tetap dianggap berhasil diganti", func(t *testing.T) {
		s := NewGenreService(&fakeGenreRepo{findErr: repository.ErrNotFound}, &fakeGenreMoviesRepo{})
		if got, err := s.updateAndSync(context.Background(), "64b7f0c2a1b2c3d4e5f60701", "Laga"); err != nil || got.Name != "Laga" {
			t.Errorf("dapat %+v, %v", got, err)
		}
	})

	t.Run("gagal membaca ulang tidak dianggap berhasil", func(t *testing.T) {
		timeout := errors.New("timeout")
		s := NewGenreService(&fakeGenreRepo{findErr: timeout}, &fakeGenreMoviesRepo{})
		if _, err := s.updateAndSync(context.Background(), "64b7f0c2a1b2c3d4e5f60701", "Laga"); !errors.Is(err, timeout) {
			t.Errorf("ingin timeout, dapat %v", err)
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

	t.Run("gagal mengembalikan penanda tidak disembunyikan", func(t *testing.T) {
		revert, exists := errors.New("revert gagal"), errors.New("timeout")

		s := NewGenreService(&fakeGenreRepo{revertErr: revert}, &fakeGenreMoviesRepo{inUse: true})
		if err := s.deleteIfUnused(context.Background(), id); !errors.Is(err, revert) {
			t.Errorf("genre dipakai: ingin error revert, dapat %v", err)
		}

		s = NewGenreService(&fakeGenreRepo{revertErr: revert}, &fakeGenreMoviesRepo{existsErr: exists})
		if err := s.deleteIfUnused(context.Background(), id); !errors.Is(err, revert) || !errors.Is(err, exists) {
			t.Errorf("pemeriksaan gagal: ingin kedua error, dapat %v", err)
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

func callGenreRoute(t *testing.T, genres *fakeGenreRepo, movies *fakeGenreMoviesRepo, method, path, body string) response {
	t.Helper()
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	s := NewGenreService(genres, movies)
	app.Get("/genres", s.List)
	app.Post("/genres", s.Create)
	app.Put("/genres/:id", s.Replace)
	app.Delete("/genres/:id", s.Delete)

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

func TestGenreManagementStatus(t *testing.T) {
	unknown := errors.New("koneksi putus ke 10.0.0.5")

	tests := []struct {
		name     string
		method   string
		path     string
		body     string
		genres   fakeGenreRepo
		movies   fakeGenreMoviesRepo
		status   int
		code     string
		location string
	}{
		{"POST valid 201 dan Location", "POST", "/genres", `{"name":"  Komedi  "}`, fakeGenreRepo{}, fakeGenreMoviesRepo{}, 201, "", "/genres/genre-1"},
		{"POST JSON rusak 400", "POST", "/genres", `{`, fakeGenreRepo{}, fakeGenreMoviesRepo{}, 400, helper.CodeBadRequest, ""},
		{"POST nama kosong 422", "POST", "/genres", `{"name":"   "}`, fakeGenreRepo{}, fakeGenreMoviesRepo{}, 422, helper.CodeValidation, ""},
		{"POST nama ganda 409 CONFLICT", "POST", "/genres", `{"name":"komedi"}`, fakeGenreRepo{err: repository.ErrDuplicate}, fakeGenreMoviesRepo{}, 409, helper.CodeConflict, ""},
		{"POST error database 500 tanpa detail", "POST", "/genres", `{"name":"Komedi"}`, fakeGenreRepo{err: unknown}, fakeGenreMoviesRepo{}, 500, helper.CodeInternal, ""},

		{"PUT valid 200", "PUT", "/genres/1", `{"name":"  Laga  "}`, fakeGenreRepo{}, fakeGenreMoviesRepo{}, 200, "", ""},
		{"PUT id salah format 400", "PUT", "/genres/salah", `{"name":"Laga"}`, fakeGenreRepo{err: repository.ErrInvalidID}, fakeGenreMoviesRepo{}, 400, helper.CodeBadRequest, ""},
		{"PUT tidak ada 404", "PUT", "/genres/1", `{"name":"Laga"}`, fakeGenreRepo{err: repository.ErrNotFound}, fakeGenreMoviesRepo{}, 404, helper.CodeNotFound, ""},
		{"PUT nama ganda 409 CONFLICT", "PUT", "/genres/1", `{"name":"drama"}`, fakeGenreRepo{err: repository.ErrDuplicate}, fakeGenreMoviesRepo{}, 409, helper.CodeConflict, ""},

		{"DELETE valid 204", "DELETE", "/genres/1", "", fakeGenreRepo{}, fakeGenreMoviesRepo{}, 204, "", ""},
		{"DELETE id salah format 400", "DELETE", "/genres/salah", "", fakeGenreRepo{beginErr: repository.ErrInvalidID}, fakeGenreMoviesRepo{}, 400, helper.CodeBadRequest, ""},
		{"DELETE tidak ada 404", "DELETE", "/genres/1", "", fakeGenreRepo{beginErr: repository.ErrNotFound}, fakeGenreMoviesRepo{}, 404, helper.CodeNotFound, ""},
		{"DELETE dipakai film 409 GENRE_IN_USE", "DELETE", "/genres/1", "", fakeGenreRepo{}, fakeGenreMoviesRepo{inUse: true}, 409, helper.CodeGenreInUse, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := callGenreRoute(t, &tt.genres, &tt.movies, tt.method, tt.path, tt.body)
			if got.status != tt.status {
				t.Fatalf("dapat status %d %s, ingin %d", got.status, got.body, tt.status)
			}
			if tt.code != "" && got.Code != tt.code {
				t.Errorf("dapat kode %q, ingin %q (body=%s)", got.Code, tt.code, got.body)
			}
			if tt.location != "" && got.location != tt.location {
				t.Errorf("Location salah: dapat %q, ingin %q", got.location, tt.location)
			}
			if strings.Contains(got.body, "10.0.0.5") {
				t.Errorf("detail teknis bocor: %s", got.body)
			}
		})
	}
}

func TestGenreCreateMenyimpanNamaRapi(t *testing.T) {
	longest := strings.Repeat("é", maxGenreNameLength)
	for raw, want := range map[string]string{"  Komedi ": "Komedi", " " + longest + " ": longest} {
		genres := &fakeGenreRepo{}
		got := callGenreRoute(t, genres, &fakeGenreMoviesRepo{}, "POST", "/genres", `{"name":"`+raw+`"}`)
		if got.status != 201 || genres.createdName != want {
			t.Errorf("%q dijawab %d dan disimpan sebagai %q", raw, got.status, genres.createdName)
		}
	}

	got := callGenreRoute(t, &fakeGenreRepo{}, &fakeGenreMoviesRepo{}, "POST", "/genres", `{"name":"`+longest+`x"}`)
	if got.status != 422 || got.Fields["name"] != "maksimal 100 karakter" {
		t.Errorf("101 karakter dijawab %d %v", got.status, got.Fields)
	}
}
