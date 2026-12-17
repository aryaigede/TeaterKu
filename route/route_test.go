package route

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
)

func TestProtectedMovieAndAuthRoutes(t *testing.T) {
	tokens, err := helper.NewJWTManager("0123456789abcdef0123456789abcdef", "teaterku", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	authorizer := helper.NewAuthorizer(map[string][]string{
		"admin": {helper.PermMovieManage, helper.PermUserList, helper.PermRoleAssign},
		"user":  {},
	})
	userToken, err := tokens.GenerateAccessToken("65f000000000000000000001", "user")
	if err != nil {
		t.Fatal(err)
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return helper.Fail(c, helper.ToAppError(err))
		},
	})
	Register(app, Services{
		Auth:       service.NewAuthService(nil, nil, nil, service.AuthConfig{JWTManager: tokens, AccessTTL: time.Hour, RefreshTTL: 24 * time.Hour}),
		User:       service.NewUserService(nil, nil),
		Tokens:     tokens,
		Authorizer: authorizer,
	})

	// /auth/me tanpa token -> 401
	resMe, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer resMe.Body.Close()
	if resMe.StatusCode != http.StatusUnauthorized {
		t.Fatalf("GET /auth/me tanpa token = %d, ingin 401", resMe.StatusCode)
	}

	// POST /movies tanpa token -> 401, role user -> 403
	reqNoToken := httptest.NewRequest(http.MethodPost, "/api/v1/movies", bytes.NewBufferString(`{}`))
	reqNoToken.Header.Set("Content-Type", "application/json")
	resNoToken, err := app.Test(reqNoToken)
	if err != nil {
		t.Fatal(err)
	}
	defer resNoToken.Body.Close()
	if resNoToken.StatusCode != http.StatusUnauthorized {
		t.Fatalf("POST /movies tanpa token = %d, ingin 401", resNoToken.StatusCode)
	}

	reqUser := httptest.NewRequest(http.MethodPost, "/api/v1/movies", bytes.NewBufferString(`{}`))
	reqUser.Header.Set("Content-Type", "application/json")
	reqUser.Header.Set("Authorization", "Bearer "+userToken)
	resUser, err := app.Test(reqUser)
	if err != nil {
		t.Fatal(err)
	}
	defer resUser.Body.Close()
	if resUser.StatusCode != http.StatusForbidden {
		t.Fatalf("POST /movies role user = %d, ingin 403", resUser.StatusCode)
	}

	// Rate limit login: 5x boleh lewat ke service (bukan 429), ke-6 harus 429.
	for i := 1; i <= 6; i++ {
		reqLogin := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
		reqLogin.Header.Set("Content-Type", "application/json")
		resLogin, err := app.Test(reqLogin)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.ReadAll(resLogin.Body)
		_ = resLogin.Body.Close()
		if i <= 5 && resLogin.StatusCode == http.StatusTooManyRequests {
			t.Fatalf("login ke-%d tidak boleh kena rate limit", i)
		}
		if i == 6 && resLogin.StatusCode != http.StatusTooManyRequests {
			t.Fatalf("login ke-6 harus 429, dapat %d", resLogin.StatusCode)
		}
	}
}

// TestSkeletonRoutes memastikan route kerangka sudah terdaftar dan
// menjawab 501, bukan 404 (URL tidak ada) atau 405 (method salah).
func TestSkeletonRoutes(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	// Service lain tidak dipakai di sini, jadi dibiarkan nil.
	Register(app, Services{
		Studio:      service.NewStudioService(),
		Showtime:    service.NewShowtimeService(),
		Reservation: service.NewReservationService(),
	})

	tests := []struct{ method, path string }{
		{"GET", "/api/v1/studios"},
		{"POST", "/api/v1/studios"},
		{"GET", "/api/v1/showtimes"},
		{"POST", "/api/v1/showtimes"},
		{"PATCH", "/api/v1/showtimes/64b7f0c2a1b2c3d4e5f60718"},
		{"DELETE", "/api/v1/showtimes/64b7f0c2a1b2c3d4e5f60718"},
		{"GET", "/api/v1/showtimes/64b7f0c2a1b2c3d4e5f60718/seats"},
		{"GET", "/api/v1/reservations"},
		{"POST", "/api/v1/reservations"},
		{"GET", "/api/v1/reservations/mine"},
		{"GET", "/api/v1/reservations/64b7f0c2a1b2c3d4e5f60718"},
		{"PATCH", "/api/v1/reservations/64b7f0c2a1b2c3d4e5f60718"},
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

// TestMineSebelumDetail memeriksa urutan pendaftaran langsung, karena selama
// masih kerangka kedua route menjawab 501 dan urutan yang salah tidak terlihat
// dari responsnya.
func TestMineSebelumDetail(t *testing.T) {
	app := fiber.New()
	Register(app, Services{Reservation: service.NewReservationService()})

	mine, detail := -1, -1
	for i, r := range app.GetRoutes() {
		if r.Method != fiber.MethodGet {
			continue
		}
		switch r.Path {
		case "/api/v1/reservations/mine":
			mine = i
		case "/api/v1/reservations/:id":
			detail = i
		}
	}
	if mine == -1 || detail == -1 || mine > detail {
		t.Errorf("posisi /mine = %d dan /:id = %d, /mine harus terdaftar lebih dulu", mine, detail)
	}
}
