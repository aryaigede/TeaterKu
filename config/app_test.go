package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

func TestResponsDanLog(t *testing.T) {
	tests := []struct {
		name, method, path string
		status             int
		code, level        string
	}{
		{"sukses", "GET", "/ok", 200, "", "INFO"},
		{"URL tidak dikenal", "GET", "/tidak-ada", 404, helper.CodeNotFound, "WARN"},
		{"method salah", "DELETE", "/ok", 405, helper.CodeMethodNotAllowed, "WARN"},
		{"error tidak dikenal", "GET", "/rusak", 500, helper.CodeInternal, "ERROR"},
		{"panic", "GET", "/panic", 500, helper.CodeInternal, "ERROR"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			app := NewApp(Env{}, slog.New(slog.NewJSONHandler(&logs, nil)))
			app.Get("/ok", func(c *fiber.Ctx) error { return helper.OK(c, "ok", nil) })
			app.Get("/rusak", func(c *fiber.Ctx) error { return errors.New("detail rahasia") })
			app.Get("/panic", func(c *fiber.Ctx) error { panic("detail rahasia") })

			res, err := app.Test(httptest.NewRequest(tt.method, tt.path, nil))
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
			if strings.Contains(string(body), "rahasia") {
				t.Errorf("detail teknis bocor ke client: %s", body)
			}
			if tt.status == 500 && !strings.Contains(logs.String(), "detail rahasia") {
				t.Error("penyebab error 500 harus tercatat di log")
			}

			var entry struct {
				Level     string `json:"level"`
				Msg       string `json:"msg"`
				Status    int    `json:"status"`
				RequestID string `json:"request_id"`
			}
			lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
			if err := json.Unmarshal([]byte(lines[len(lines)-1]), &entry); err != nil {
				t.Fatal(err)
			}
			if entry.Msg != "request" || entry.Status != res.StatusCode || entry.Level != tt.level {
				t.Errorf("access log salah: %+v", entry)
			}
			if entry.RequestID == "" || entry.RequestID != res.Header.Get("X-Request-ID") {
				t.Errorf("request_id di log berbeda dengan header: %+v", entry)
			}
		})
	}
}

func TestCORS(t *testing.T) {
	tests := []struct {
		name    string
		allowed []string
		origin  string
		want    string
	}{
		{"origin terdaftar", []string{"http://localhost:5173"}, "http://localhost:5173", "http://localhost:5173"},
		{"origin asing", []string{"http://localhost:5173"}, "http://jahat.example", ""},
		{"daftar kosong", nil, "http://jahat.example", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := NewApp(Env{AllowedOrigins: tt.allowed}, slog.New(slog.DiscardHandler))
			app.Get("/ok", func(c *fiber.Ctx) error { return helper.OK(c, "ok", nil) })

			req := httptest.NewRequest("GET", "/ok", nil)
			req.Header.Set("Origin", tt.origin)
			res, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if got := res.Header.Get("Access-Control-Allow-Origin"); got != tt.want {
				t.Errorf("dapat %q, ingin %q", got, tt.want)
			}
		})
	}
}
