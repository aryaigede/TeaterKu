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

// TestReportSkeletonRoutes memastikan kedua endpoint laporan menjawab 501
// NOT_IMPLEMENTED dan path laporan yang tidak terdaftar menjawab 404 JSON.
func TestReportSkeletonRoutes(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	Register(app, Services{Report: service.NewReportService()})

	tests := []struct {
		name   string
		path   string
		status int
		code   string
	}{
		{"occupancy 501", "/api/v1/reports/occupancy?date=2026-12-20", fiber.StatusNotImplemented, helper.CodeNotImplemented},
		{"revenue 501", "/api/v1/reports/revenue?from=2026-12-01&to=2026-12-31", fiber.StatusNotImplemented, helper.CodeNotImplemented},
		{"ngawur 404", "/api/v1/reports/ngawur", fiber.StatusNotFound, helper.CodeNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := app.Test(httptest.NewRequest("GET", tt.path, nil))
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}
			if res.StatusCode != tt.status || !strings.Contains(string(body), tt.code) {
				t.Errorf("dapat %d %s, ingin %d %s", res.StatusCode, body, tt.status, tt.code)
			}
		})
	}
}
