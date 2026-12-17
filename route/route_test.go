package route

import (
	"io"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
)

// newSecuredApp merakit semua route dengan role uji "lengkap" yang punya semua
// permission, dan satu role "tanpa <permission>" untuk setiap permission.
func newSecuredApp(t *testing.T) (*fiber.App, *helper.JWTManager) {
	t.Helper()
	tokens, err := helper.NewJWTManager("0123456789abcdef0123456789abcdef", "teaterku", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	all := []string{
		helper.PermGenreManage, helper.PermMovieManage, helper.PermStudioManage,
		helper.PermShowtimeManage, helper.PermReservationReadAny, helper.PermReportRead,
		helper.PermUserList, helper.PermRoleAssign,
	}
	roles := map[string][]string{"lengkap": all}
	for _, missing := range all {
		roles["tanpa "+missing] = slices.DeleteFunc(slices.Clone(all), func(p string) bool { return p == missing })
	}

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	// Repository-nya nil, jadi request yang lolos penjagaan harus berhenti di
	// validasi sebelum menyentuh database.
	Register(app, Services{
		Movie:      service.NewMovieService(nil, nil),
		Auth:       service.NewAuthService(nil, nil, nil, service.AuthConfig{JWTManager: tokens, AccessTTL: time.Hour, RefreshTTL: 24 * time.Hour}),
		User:       service.NewUserService(nil, nil),
		Tokens:     tokens,
		Authorizer: helper.NewAuthorizer(roles),
	})
	return app, tokens
}

// requestStatus mengirim request JSON dan mengembalikan statusnya. role kosong
// berarti tanpa token.
func requestStatus(t *testing.T, app *fiber.App, tokens *helper.JWTManager, method, path, body, role string) int {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if role != "" {
		token, err := tokens.GenerateAccessToken("65f000000000000000000001", role)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	return res.StatusCode
}

// TestRouteDijagaPermission memastikan tiap route menuntut permission yang
// tepat: role yang punya semua permission kecuali yang satu itu tetap ditolak.
func TestRouteDijagaPermission(t *testing.T) {
	app, tokens := newSecuredApp(t)
	const movie = "/api/v1/movies/64b7f0c2a1b2c3d4e5f60718"
	tests := []struct {
		method, path, permission string
		// passed adalah status dari service setelah penjagaan dilewati. Nol
		// berarti tidak diuji di sini karena langsung butuh database.
		passed int
	}{
		{"POST", "/api/v1/movies", helper.PermMovieManage, 422},
		{"PUT", movie, helper.PermMovieManage, 422},
		{"PATCH", movie, helper.PermMovieManage, 400},
		{"DELETE", movie, helper.PermMovieManage, 0},
		{"GET", "/api/v1/users?limit=abc", helper.PermUserList, 400},
		{"PATCH", "/api/v1/users/64b7f0c2a1b2c3d4e5f60718/role", helper.PermRoleAssign, 422},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			if got := requestStatus(t, app, tokens, tt.method, tt.path, "{}", ""); got != 401 {
				t.Errorf("tanpa token: dapat %d, ingin 401", got)
			}
			if got := requestStatus(t, app, tokens, tt.method, tt.path, "{}", "tanpa "+tt.permission); got != 403 {
				t.Errorf("tanpa permission %s: dapat %d, ingin 403", tt.permission, got)
			}
			if tt.passed == 0 {
				return
			}
			if got := requestStatus(t, app, tokens, tt.method, tt.path, "{}", "lengkap"); got != tt.passed {
				t.Errorf("dengan permission: dapat %d, ingin %d", got, tt.passed)
			}
		})
	}
}

func TestMeButuhLogin(t *testing.T) {
	app, tokens := newSecuredApp(t)
	if got := requestStatus(t, app, tokens, "GET", "/api/v1/auth/me", "", ""); got != 401 {
		t.Errorf("dapat %d, ingin 401", got)
	}
}

// TestRouteTidakTerbukaTanpaTokens meniru main.go yang lupa mengisi Tokens dan
// Authorizer. Route yang dijaga tidak boleh ikut terbuka.
func TestRouteTidakTerbukaTanpaTokens(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	Register(app, Services{Movie: service.NewMovieService(nil, nil), User: service.NewUserService(nil, nil)})

	for _, tt := range []struct{ method, path string }{
		{"POST", "/api/v1/movies"},
		{"GET", "/api/v1/users?limit=abc"},
		{"PATCH", "/api/v1/users/64b7f0c2a1b2c3d4e5f60718/role"},
	} {
		if got := requestStatus(t, app, nil, tt.method, tt.path, "{}", ""); got != 401 {
			t.Errorf("%s %s: dapat %d, ingin 401", tt.method, tt.path, got)
		}
	}
}

func TestLoginDibatasiLimaKaliPerMenit(t *testing.T) {
	app, _ := newSecuredApp(t)
	login := func() (int, string, string) {
		req := httptest.NewRequest("POST", "/api/v1/auth/login", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, res.Header.Get("Retry-After"), string(body)
	}

	for i := 1; i <= 5; i++ {
		if status, _, body := login(); status != 422 {
			t.Fatalf("login ke-%d harus sampai ke service (422), dapat %d %s", i, status, body)
		}
	}
	status, retryAfter, body := login()
	if status != 429 || retryAfter == "" || !strings.Contains(body, helper.CodeTooManyRequests) {
		t.Errorf("login ke-6: dapat %d, Retry-After %q, %s; ingin 429", status, retryAfter, body)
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
