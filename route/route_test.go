package route

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
)

// TestSkeletonRoutes memastikan route kerangka sudah terdaftar dan
// menjawab 501, bukan 404 (URL tidak ada) atau 405 (method salah).
func TestSkeletonRoutes(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	// Service lain tidak dipakai di sini, jadi dibiarkan nil.
	Register(app, Services{
		Auth:     service.NewAuthService(),
		User:     service.NewUserService(),
		Studio:   service.NewStudioService(),
		Showtime: service.NewShowtimeService(),
	})

	tests := []struct{ method, path string }{
		{"POST", "/api/v1/auth/register"},
		{"POST", "/api/v1/auth/login"},
		{"POST", "/api/v1/auth/refresh"},
		{"POST", "/api/v1/auth/logout"},
		{"GET", "/api/v1/auth/me"},
		{"GET", "/api/v1/users"},
		{"PATCH", "/api/v1/users/64b7f0c2a1b2c3d4e5f60718/role"},
		{"GET", "/api/v1/studios"},
		{"POST", "/api/v1/studios"},
		{"GET", "/api/v1/showtimes"},
		{"POST", "/api/v1/showtimes"},
		{"PATCH", "/api/v1/showtimes/64b7f0c2a1b2c3d4e5f60718"},
		{"DELETE", "/api/v1/showtimes/64b7f0c2a1b2c3d4e5f60718"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			res, err := app.Test(httptest.NewRequest(tt.method, tt.path, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != fiber.StatusNotImplemented || !strings.Contains(string(body), helper.CodeNotImplemented) {
				t.Errorf("dapat %d %s, ingin 501 %s", res.StatusCode, body, helper.CodeNotImplemented)
			}
		})
	}
}
