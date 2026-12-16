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

// TestGenreSkeletonRoutes memastikan endpoint kerangka genre menjawab 501
// NOT_IMPLEMENTED, termasuk saat id pada path salah format.
func TestGenreSkeletonRoutes(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	Register(app, Services{Genre: service.NewGenreService(nil, nil)})

	tests := []struct{ method, path string }{
		{"POST", "/api/v1/genres"},
		{"PUT", "/api/v1/genres/64b7f0c2a1b2c3d4e5f60701"},
		{"PUT", "/api/v1/genres/id-salah-format"},
		{"DELETE", "/api/v1/genres/64b7f0c2a1b2c3d4e5f60701"},
		{"DELETE", "/api/v1/genres/id-salah-format"},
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
