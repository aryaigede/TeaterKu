package service

import (
	"errors"
	"reflect"
	"testing"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/helper"
)

func ptr[T any](value T) *T { return &value }

func TestParseMovieLimit(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		want       int
		wantStatus int // 0 berarti harus diterima
	}{
		{"kosong memakai bawaan", "", 10, 0},
		{"batas bawah", "1", 1, 0},
		{"batas atas", "100", 100, 0},
		{"nol", "0", 0, 422},
		{"di atas batas", "101", 0, 422},
		{"negatif", "-1", 0, 422},
		{"angka terlalu besar", "99999999999999999999", 0, 422},
		{"bukan angka", "abc", 0, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseMovieLimit(tt.raw)
			if tt.wantStatus == 0 {
				if err != nil || got != tt.want {
					t.Fatalf("dapat %d, %v; ingin %d tanpa error", got, err, tt.want)
				}
				return
			}
			var appErr *helper.AppError
			if !errors.As(err, &appErr) || appErr.Status != tt.wantStatus {
				t.Fatalf("dapat %d, %v; ingin status %d", got, err, tt.wantStatus)
			}
		})
	}
}

func TestNewMovie(t *testing.T) {
	genre := model.GenreSummary{ID: "g1", Name: "Drama"}
	tests := []struct {
		name            string
		title           string
		description     string
		wantTitle       string
		wantDescription string
	}{
		{"tanpa spasi tambahan", "Laskar Pelangi", "Kisah sekolah", "Laskar Pelangi", "Kisah sekolah"},
		{"spasi di awal dan akhir dibuang", "  Laskar Pelangi  ", "\t Kisah sekolah \n", "Laskar Pelangi", "Kisah sekolah"},
		{"deskripsi hanya spasi", "Laskar Pelangi", "   ", "Laskar Pelangi", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := newMovie(model.MovieRequest{
				Title:           tt.title,
				Description:     tt.description,
				PosterURL:       "https://example.com/p.jpg",
				DurationMinutes: 120,
			}, genre)
			want := model.Movie{
				Title:           tt.wantTitle,
				Description:     tt.wantDescription,
				PosterURL:       "https://example.com/p.jpg",
				DurationMinutes: 120,
				Genre:           genre,
			}
			if got != want {
				t.Errorf("dapat %+v, ingin %+v", got, want)
			}
		})
	}
}

func TestReplaceMovie(t *testing.T) {
	genre := model.GenreSummary{ID: "g1", Name: "Drama"}
	tests := []struct {
		name string
		req  model.MovieRequest
	}{
		{"semua field diisi", model.MovieRequest{Title: "Judul", Description: "Isi", PosterURL: "https://example.com/p.jpg", DurationMinutes: 90}},
		{"field opsional kosong tetap terisi", model.MovieRequest{Title: "Judul", DurationMinutes: 90}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := replaceMovie(tt.req, genre)
			if got.Title == nil || got.Description == nil || got.PosterURL == nil ||
				got.DurationMinutes == nil || got.Genre == nil {
				t.Fatalf("ada field nil: %+v", got)
			}
			if *got.Title != tt.req.Title || *got.Description != tt.req.Description ||
				*got.PosterURL != tt.req.PosterURL || *got.DurationMinutes != tt.req.DurationMinutes ||
				*got.Genre != genre {
				t.Errorf("isi tidak sama dengan request %+v", tt.req)
			}
		})
	}
}

func TestPatchMovie(t *testing.T) {
	genre := model.GenreSummary{ID: "g1", Name: "Drama"}
	tests := []struct {
		name  string
		req   model.PatchMovieRequest
		genre *model.GenreSummary
		want  model.MovieChanges
	}{
		{"tidak ada yang dikirim", model.PatchMovieRequest{}, nil, model.MovieChanges{}},
		{"hanya judul", model.PatchMovieRequest{Title: ptr("  Baru  ")}, nil, model.MovieChanges{Title: ptr("Baru")}},
		{"deskripsi dikosongkan", model.PatchMovieRequest{Description: ptr("")}, nil, model.MovieChanges{Description: ptr("")}},
		{"poster dan durasi", model.PatchMovieRequest{PosterURL: ptr(""), DurationMinutes: ptr(100)}, nil, model.MovieChanges{PosterURL: ptr(""), DurationMinutes: ptr(100)}},
		{"hanya genre", model.PatchMovieRequest{GenreID: ptr("g1")}, &genre, model.MovieChanges{Genre: &genre}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := patchMovie(tt.req, tt.genre)
			// DeepEqual membandingkan isi pointer, dan nil tidak sama dengan "".
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("dapat %+v, ingin %+v", got, tt.want)
			}
		})
	}
}

func TestIsEmptyPatch(t *testing.T) {
	tests := []struct {
		name string
		req  model.PatchMovieRequest
		want bool
	}{
		{"kosong", model.PatchMovieRequest{}, true},
		{"hanya judul", model.PatchMovieRequest{Title: ptr("Baru")}, false},
		{"hanya deskripsi kosong", model.PatchMovieRequest{Description: ptr("")}, false},
		{"hanya poster", model.PatchMovieRequest{PosterURL: ptr("")}, false},
		{"hanya durasi", model.PatchMovieRequest{DurationMinutes: ptr(90)}, false},
		{"hanya genre", model.PatchMovieRequest{GenreID: ptr("g1")}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isEmptyPatch(tt.req); got != tt.want {
				t.Errorf("dapat %v, ingin %v", got, tt.want)
			}
		})
	}
}
