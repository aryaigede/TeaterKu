package helper

import (
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/aryaigede/TeaterKu/app/model"
)

// checkFields membandingkan field yang ditolak. want nil berarti harus valid.
func checkFields(t *testing.T, err error, want map[string]string) {
	t.Helper()
	if want == nil {
		if err != nil {
			t.Fatalf("seharusnya valid, dapat %v", err)
		}
		return
	}
	var appErr *AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("ingin AppError, dapat %v", err)
	}
	if appErr.Status != 422 || !maps.Equal(appErr.Fields, want) {
		t.Errorf("dapat %d %v, ingin 422 %v", appErr.Status, appErr.Fields, want)
	}
}

// urlWithLength membuat URL dengan panjang tepat n karakter.
func urlWithLength(n int) string {
	const prefix = "https://example.com/"
	return prefix + strings.Repeat("a", n-len(prefix))
}

func TestMovieRequest(t *testing.T) {
	tests := []struct {
		name   string
		change func(*model.MovieRequest)
		want   map[string]string
	}{
		{"hanya field wajib", func(r *model.MovieRequest) {}, nil},
		{"judul 200 karakter", func(r *model.MovieRequest) { r.Title = strings.Repeat("é", 200) }, nil},
		{"judul 201 karakter", func(r *model.MovieRequest) { r.Title = strings.Repeat("a", 201) }, map[string]string{"title": "maksimal 200 karakter"}},
		{"judul kosong", func(r *model.MovieRequest) { r.Title = "" }, map[string]string{"title": "wajib diisi"}},
		{"judul hanya spasi", func(r *model.MovieRequest) { r.Title = "  \t " }, map[string]string{"title": "wajib diisi"}},
		{"durasi 0", func(r *model.MovieRequest) { r.DurationMinutes = 0 }, map[string]string{"duration_minutes": "minimal 1"}},
		{"durasi 1", func(r *model.MovieRequest) { r.DurationMinutes = 1 }, nil},
		{"durasi 600", func(r *model.MovieRequest) { r.DurationMinutes = 600 }, nil},
		{"durasi 601", func(r *model.MovieRequest) { r.DurationMinutes = 601 }, map[string]string{"duration_minutes": "maksimal 600"}},
		{"genre kosong", func(r *model.MovieRequest) { r.GenreID = "" }, map[string]string{"genre_id": "wajib diisi"}},
		{"genre salah format bukan urusan 422", func(r *model.MovieRequest) { r.GenreID = "bukan-id" }, nil},
		{"deskripsi 2000 karakter", func(r *model.MovieRequest) { r.Description = strings.Repeat("a", 2000) }, nil},
		{"deskripsi 2001 karakter", func(r *model.MovieRequest) { r.Description = strings.Repeat("a", 2001) }, map[string]string{"description": "maksimal 2000 karakter"}},
		{"poster 500 karakter", func(r *model.MovieRequest) { r.PosterURL = urlWithLength(500) }, nil},
		{"poster 501 karakter", func(r *model.MovieRequest) { r.PosterURL = urlWithLength(501) }, map[string]string{"poster_url": "maksimal 500 karakter"}},
		{"poster bukan URL", func(r *model.MovieRequest) { r.PosterURL = "poster.jpg" }, map[string]string{"poster_url": "format URL tidak valid"}},
		{"poster javascript", func(r *model.MovieRequest) { r.PosterURL = "javascript:alert(1)" }, map[string]string{"poster_url": "format URL tidak valid"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := model.MovieRequest{Title: "Film", DurationMinutes: 120, GenreID: "6b2228b1ca9b257ba566728d"}
			tt.change(&req)
			checkFields(t, ValidateStruct(&req), tt.want)
		})
	}
}

func TestPatchMovieRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"tanpa field", `{}`, nil},
		{"null sama dengan tidak dikirim", `{"title":null,"duration_minutes":null}`, nil},
		{"satu field", `{"duration_minutes":90}`, nil},
		{"deskripsi dan poster dikosongkan", `{"description":"","poster_url":""}`, nil},
		{"judul dikosongkan", `{"title":""}`, map[string]string{"title": "wajib diisi"}},
		{"judul hanya spasi", `{"title":"  "}`, map[string]string{"title": "wajib diisi"}},
		{"genre dikosongkan", `{"genre_id":""}`, map[string]string{"genre_id": "wajib diisi"}},
		{"durasi 0", `{"duration_minutes":0}`, map[string]string{"duration_minutes": "minimal 1"}},
		{"durasi 601", `{"duration_minutes":601}`, map[string]string{"duration_minutes": "maksimal 600"}},
		{"poster bukan URL", `{"poster_url":"poster.jpg"}`, map[string]string{"poster_url": "format URL tidak valid"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req model.PatchMovieRequest
			if err := json.Unmarshal([]byte(tt.body), &req); err != nil {
				t.Fatal(err)
			}
			checkFields(t, ValidateStruct(&req), tt.want)
		})
	}
}

func TestPatchMovieRequestMembedakanKosongDanTidakDikirim(t *testing.T) {
	var req model.PatchMovieRequest
	if err := json.Unmarshal([]byte(`{"description":""}`), &req); err != nil {
		t.Fatal(err)
	}
	if req.Description == nil || *req.Description != "" {
		t.Error("description yang dikosongkan harus berupa pointer ke teks kosong")
	}
	if req.Title != nil {
		t.Error("title yang tidak dikirim harus nil")
	}
}
