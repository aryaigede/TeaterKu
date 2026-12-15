package helper

import (
	"errors"
	"fmt"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/repository"
)

func TestToAppError(t *testing.T) {
	unknown := errors.New("dial tcp 10.0.0.5:27017: connection refused")

	tests := []struct {
		name    string
		err     error
		status  int
		code    string
		message string
	}{
		{"id salah format", repository.ErrInvalidID, 400, CodeBadRequest, "format id tidak valid"},
		{"data tidak ada", repository.ErrNotFound, 404, CodeNotFound, "data tidak ditemukan"},
		{"data ganda", repository.ErrDuplicate, 409, CodeConflict, "data sudah ada"},
		{"sentinel yang dibungkus", fmt.Errorf("cari film: %w", repository.ErrNotFound), 404, CodeNotFound, "data tidak ditemukan"},
		{"pesan khusus dari service", NotFound("film tidak ditemukan"), 404, CodeNotFound, "film tidak ditemukan"},
		{"AppError yang dibungkus", fmt.Errorf("buat film: %w", NotFound("genre tidak ditemukan")), 404, CodeNotFound, "genre tidak ditemukan"},
		{"kerangka", NotImplemented(), 501, CodeNotImplemented, "fitur belum tersedia"},
		{"URL tidak dikenal", fiber.NewError(404, "Cannot GET /rahasia"), 404, CodeNotFound, "endpoint tidak ditemukan"},
		{"method salah", fiber.ErrMethodNotAllowed, 405, CodeMethodNotAllowed, "method tidak didukung untuk endpoint ini"},
		{"isi terlalu besar", fiber.ErrRequestEntityTooLarge, 413, CodePayloadTooLarge, "isi request terlalu besar"},
		{"4xx Fiber lainnya", fiber.ErrRequestTimeout, 400, CodeBadRequest, "permintaan tidak valid"},
		{"5xx Fiber", fiber.NewError(500, "detail teknis"), 500, CodeInternal, "terjadi kesalahan pada server"},
		{"error tidak dikenal", unknown, 500, CodeInternal, "terjadi kesalahan pada server"},
		{"nil", nil, 500, CodeInternal, "terjadi kesalahan pada server"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToAppError(tt.err)
			if got.Status != tt.status || got.Code != tt.code || got.Message != tt.message {
				t.Errorf("dapat %d %s %q, ingin %d %s %q",
					got.Status, got.Code, got.Message, tt.status, tt.code, tt.message)
			}
		})
	}

	if !errors.Is(ToAppError(unknown), unknown) {
		t.Error("penyebab asli harus tetap tersimpan untuk log")
	}
}
