package service

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

type fakePinger struct {
	err         error
	hasDeadline bool
}

func (f *fakePinger) Ping(ctx context.Context) error {
	_, f.hasDeadline = ctx.Deadline()
	return f.err
}

func TestHealthCheck(t *testing.T) {
	tests := []struct {
		name    string
		pingErr error
		status  int
		want    string
	}{
		{"database hidup", nil, 200, `"database":"up"`},
		{"database mati", errors.New("dial tcp 10.0.0.5:27017: refused"), 503, helper.CodeServiceUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pinger := &fakePinger{err: tt.pingErr}
			app := fiber.New(fiber.Config{
				ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
			})
			app.Get("/health", NewHealthService(pinger).Check)

			res, err := app.Test(httptest.NewRequest("GET", "/health", nil))
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			body, err := io.ReadAll(res.Body)
			if err != nil {
				t.Fatal(err)
			}

			if res.StatusCode != tt.status || !strings.Contains(string(body), tt.want) {
				t.Errorf("dapat %d %s, ingin %d %s", res.StatusCode, body, tt.status, tt.want)
			}
			if strings.Contains(string(body), "10.0.0.5") {
				t.Errorf("alamat database bocor ke client: %s", body)
			}
			if !pinger.hasDeadline {
				t.Error("Ping harus dibatasi waktu")
			}
		})
	}
}
