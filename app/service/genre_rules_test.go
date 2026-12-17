package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/aryaigede/TeaterKu/helper"
)

func TestNormalizeGenreName(t *testing.T) {
	exact100 := strings.Repeat("a", 100)
	over101 := strings.Repeat("a", 101)
	unicode100 := strings.Repeat("é", 100)

	tests := []struct {
		name       string
		raw        string
		want       string
		wantStatus int
	}{
		{"kosong ditolak", "", "", 422},
		{"spasi saja ditolak", "   \t\n ", "", 422},
		{"batas bawah 1 karakter", "A", "A", 0},
		{"spasi awal dan akhir dibuang", "  Fiksi Ilmiah \n", "Fiksi Ilmiah", 0},
		{"batas atas tepat 100 karakter", exact100, exact100, 0},
		{"batas atas 100 karakter multibyte", unicode100, unicode100, 0},
		{"spasi tambahan di luar 100 karakter tetap aman setelah trim", "  " + exact100 + "  ", exact100, 0},
		{"melewati batas 101 karakter ditolak", over101, "", 422},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeGenreName(tt.raw)
			if tt.wantStatus == 0 {
				if err != nil || got != tt.want {
					t.Fatalf("dapat %q, %v; ingin %q tanpa error", got, err, tt.want)
				}
				return
			}
			var appErr *helper.AppError
			if !errors.As(err, &appErr) || appErr.Status != tt.wantStatus {
				t.Fatalf("dapat %q, %v; ingin status %d", got, err, tt.wantStatus)
			}
			if appErr.Fields["name"] == "" {
				t.Errorf("pesan validasi field name tidak boleh kosong")
			}
		})
	}
}

func TestGenreLocation(t *testing.T) {
	tests := []struct {
		name     string
		basePath string
		id       string
		want     string
	}{
		{"tanpa slash akhir", "/api/v1/genres", "64b7f0c2a1b2c3d4e5f60701", "/api/v1/genres/64b7f0c2a1b2c3d4e5f60701"},
		{"dengan slash akhir", "/api/v1/genres/", "64b7f0c2a1b2c3d4e5f60701", "/api/v1/genres/64b7f0c2a1b2c3d4e5f60701"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := genreLocation(tt.basePath, tt.id); got != tt.want {
				t.Errorf("dapat %q, ingin %q", got, tt.want)
			}
		})
	}
}
