package helper

import (
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
)

// newTestApp meniru perakitan di config/app.go tanpa log.
func newTestApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return Fail(c, ToAppError(err)) },
	})
	app.Use(func(c *fiber.Ctx) error {
		c.Locals(requestIDKey, "req-1")
		return c.Next()
	})
	app.Post("/items", func(c *fiber.Ctx) error {
		var req sampleRequest
		if err := ParseBody(c, &req); err != nil {
			return err
		}
		return Created(c, "/items/1", "data berhasil dibuat", req)
	})
	app.Get("/items", func(c *fiber.Ctx) error {
		var items []sampleRequest
		return List(c, "daftar berhasil diambil", items, model.Meta{Limit: 10})
	})
	app.Get("/rusak", func(c *fiber.Ctx) error {
		return errors.New("password database salah")
	})
	return app
}

func send(t *testing.T, method, path, contentType, body string) (int, string, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := newTestApp().Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, res.Header.Get("Location"), string(raw)
}

func TestParseBody(t *testing.T) {
	const valid = `{"title":"a","duration_minutes":1}`

	tests := []struct {
		name        string
		contentType string
		body        string
		status      int
		code        string
	}{
		{"valid", "application/json", valid, 201, ""},
		{"valid dengan charset", "application/json; charset=utf-8", valid, 201, ""},
		{"JSON rusak", "application/json", `{"title":`, 400, CodeBadRequest},
		{"ada sisa setelah JSON", "application/json", valid + `{}`, 400, CodeBadRequest},
		{"tipe data salah", "application/json", `{"title":"a","duration_minutes":"dua jam"}`, 400, CodeBadRequest},
		{"isi kosong", "application/json", "", 400, CodeBadRequest},
		{"data form", "application/x-www-form-urlencoded", "title=a", 415, CodeUnsupportedMediaType},
		{"tanpa Content-Type", "", valid, 415, CodeUnsupportedMediaType},
		{"aturan dilanggar", "application/json", `{"title":"","duration_minutes":0}`, 422, CodeValidation},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, location, body := send(t, "POST", "/items", tt.contentType, tt.body)
			if status != tt.status {
				t.Fatalf("dapat status %d, ingin %d: %s", status, tt.status, body)
			}
			if tt.status == 201 {
				if location != "/items/1" {
					t.Errorf("header Location salah: %q", location)
				}
				return
			}

			var got model.ErrorResponse
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatal(err)
			}
			if got.Success || got.Code != tt.code || got.Message == "" || got.RequestID != "req-1" {
				t.Errorf("isi respons salah: %s", body)
			}
			if (len(got.Fields) > 0) != (tt.status == 422) {
				t.Errorf("fields hanya untuk 422: %s", body)
			}
		})
	}
}

func TestErrorTidakDikenalTidakBocor(t *testing.T) {
	status, _, body := send(t, "GET", "/rusak", "", "")
	if status != 500 || !strings.Contains(body, CodeInternal) {
		t.Errorf("ingin 500 %s, dapat %d %s", CodeInternal, status, body)
	}
	if strings.Contains(body, "password") {
		t.Errorf("detail teknis bocor ke client: %s", body)
	}
}

func TestListKosongBukanNull(t *testing.T) {
	status, _, body := send(t, "GET", "/items", "", "")
	if status != 200 || !strings.Contains(body, `"data":[]`) {
		t.Errorf("ingin 200 dengan data [], dapat %d %s", status, body)
	}
}
