package middleware

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

const testSecret = "0123456789abcdef0123456789abcdef"

// newTestApp merakit aplikasi kecil: satu route yang butuh login, satu route
// yang butuh permission movie:manage. Error diubah jadi respons seperti di aplikasi asli.
func newTestApp(t *testing.T) (*fiber.App, *helper.JWTManager) {
	t.Helper()
	tokens, err := helper.NewJWTManager(testSecret, "teaterku", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	authorizer := helper.NewAuthorizer(map[string][]string{
		"admin": {helper.PermMovieManage},
		"user":  {},
	})

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return helper.Fail(c, helper.ToAppError(err))
		},
	})
	app.Get("/me", RequireAuth(tokens), func(c *fiber.Ctx) error {
		user, _ := helper.CurrentUser(c)
		return c.SendString(user.UserID + ":" + user.Role)
	})
	app.Post("/movies", RequireAuth(tokens), RequirePermission(authorizer, helper.PermMovieManage),
		func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusCreated) })
	// Salah pasang: RequirePermission tanpa RequireAuth di depannya.
	app.Post("/salah", RequirePermission(authorizer, helper.PermMovieManage),
		func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusCreated) })
	return app, tokens
}

func call(t *testing.T, app *fiber.App, method, path, authHeader string) int {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

func TestRequireAuth(t *testing.T) {
	app, tokens := newTestApp(t)
	valid, _ := tokens.GenerateAccessToken("u1", "user")

	// Token valid yang satu karakter tanda tangannya diubah. Yang diubah karakter
	// PERTAMA tanda tangan: karakter terakhir base64 sebagian bitnya hanya padding,
	// sehingga mengubahnya kadang tidak mengubah isi dan membuat tes tidak stabil.
	parts := strings.Split(valid, ".")
	sig := []byte(parts[2])
	if sig[0] == 'A' {
		sig[0] = 'B'
	} else {
		sig[0] = 'A'
	}
	tampered := parts[0] + "." + parts[1] + "." + string(sig)

	tests := []struct {
		name, header string
		want         int
	}{
		{"tanpa header", "", http.StatusUnauthorized},
		{"skema salah", "Basic " + valid, http.StatusUnauthorized},
		{"tanpa token", "Bearer", http.StatusUnauthorized},
		{"token kosong", "Bearer  ", http.StatusUnauthorized},
		{"token diubah satu karakter", "Bearer " + tampered, http.StatusUnauthorized},
		{"token sampah", "Bearer sampah", http.StatusUnauthorized},
		{"token valid", "Bearer " + valid, http.StatusOK},
		{"skema huruf kecil", "bearer " + valid, http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := call(t, app, http.MethodGet, "/me", tt.header); got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRequirePermission(t *testing.T) {
	app, tokens := newTestApp(t)
	admin, _ := tokens.GenerateAccessToken("u1", "admin")
	user, _ := tokens.GenerateAccessToken("u2", "user")
	hantu, _ := tokens.GenerateAccessToken("u3", "hantu")

	tests := []struct {
		name, path, header string
		want               int
	}{
		{"tanpa token", "/movies", "", http.StatusUnauthorized},
		{"role user ditolak", "/movies", "Bearer " + user, http.StatusForbidden},
		{"role tidak dikenal ditolak", "/movies", "Bearer " + hantu, http.StatusForbidden},
		{"admin diterima", "/movies", "Bearer " + admin, http.StatusCreated},
		{"tanpa RequireAuth tetap 401", "/salah", "", http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := call(t, app, http.MethodPost, tt.path, tt.header); got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPenyebabTokenDitolakHanyaUntukLog(t *testing.T) {
	tokens, err := helper.NewJWTManager(testSecret, "teaterku", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	var logged error
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			appErr := helper.ToAppError(err)
			logged = appErr.Err
			return helper.Fail(c, appErr)
		},
	})
	app.Get("/me", RequireAuth(tokens), func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer sampah")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}

	if !errors.Is(logged, helper.ErrInvalidToken) {
		t.Errorf("penyebab harus tersedia untuk log, dapat %v", logged)
	}
	if strings.Contains(string(body), "malformed") || strings.Contains(string(body), "segments") {
		t.Errorf("penyebab bocor ke client: %s", body)
	}
}
