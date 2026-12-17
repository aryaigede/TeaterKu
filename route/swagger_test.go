package route

import (
	"encoding/json"
	"io"
	"maps"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
)

const basePath = "/api/v1"

var pathParam = regexp.MustCompile(`:(\w+)`)

// swaggerDoc adalah bagian doc.json yang diperiksa di sini.
type swaggerDoc struct {
	BasePath string                                 `json:"basePath"`
	Paths    map[string]map[string]swaggerOperation `json:"paths"`
}

type swaggerOperation struct {
	Security  []map[string][]string      `json:"security"`
	Responses map[string]json.RawMessage `json:"responses"`
}

// newDocumentedApp merakit semua route beserta Swagger. Repository-nya nil, jadi
// request yang sampai ke database akan panic dan ditangkap menjadi 500. Itu
// cukup, karena yang diperiksa hanya apakah request ditolak 401 atau dijawab 501.
func newDocumentedApp(t *testing.T) *fiber.App {
	t.Helper()
	tokens, err := helper.NewJWTManager("0123456789abcdef0123456789abcdef", "teaterku", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	app.Use(recover.New())
	Register(app, Services{
		Health:      service.NewHealthService(nil),
		Movie:       service.NewMovieService(nil, nil),
		Genre:       service.NewGenreService(nil, nil),
		Auth:        service.NewAuthService(nil, nil, nil, service.AuthConfig{JWTManager: tokens}),
		User:        service.NewUserService(nil, nil),
		Studio:      service.NewStudioService(),
		Showtime:    service.NewShowtimeService(),
		Reservation: service.NewReservationService(),
		Report:      service.NewReportService(),
		Tokens:      tokens,
		Authorizer:  helper.NewAuthorizer(nil),
	})
	RegisterSwagger(app)
	return app
}

func readSwaggerDoc(t *testing.T, app *fiber.App) swaggerDoc {
	t.Helper()
	res, err := app.Test(httptest.NewRequest("GET", "/swagger/doc.json", nil))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var doc swaggerDoc
	if err := json.NewDecoder(res.Body).Decode(&doc); err != nil {
		t.Fatal(err)
	}
	if doc.BasePath != basePath {
		t.Fatalf("basePath %q, ingin %q", doc.BasePath, basePath)
	}
	return doc
}

// TestSemuaRouteAdaDiSwagger membandingkan route yang terdaftar dengan isi
// dokumen, dua arah. Kalau gagal setelah route berubah: perbaiki anotasinya lalu
// jalankan go tool swag init.
func TestSemuaRouteAdaDiSwagger(t *testing.T) {
	app := newDocumentedApp(t)

	registered := make(map[string]bool)
	for _, r := range app.GetRoutes(true) {
		path, isAPI := strings.CutPrefix(r.Path, basePath)
		// HEAD ditambahkan Fiber sendiri untuk setiap GET.
		if !isAPI || r.Method == fiber.MethodHead {
			continue
		}
		registered[r.Method+" "+pathParam.ReplaceAllString(path, "{$1}")] = true
	}
	documented := make(map[string]bool)
	for path, operations := range readSwaggerDoc(t, app).Paths {
		for method := range operations {
			documented[strings.ToUpper(method)+" "+path] = true
		}
	}

	if len(registered) == 0 {
		t.Fatal("tidak ada route yang terbaca")
	}
	for _, name := range slices.Sorted(maps.Keys(registered)) {
		if !documented[name] {
			t.Errorf("%s terdaftar, tetapi tidak ada di Swagger", name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(documented)) {
		if !registered[name] {
			t.Errorf("%s ada di Swagger, tetapi tidak terdaftar", name)
		}
	}
}

// TestSwaggerSesuaiPerilaku memanggil setiap endpoint tanpa token. Tanda gembok
// harus ada tepat pada endpoint yang menjawab 401, dan status 501 hanya pada
// endpoint yang memang masih kerangka.
func TestSwaggerSesuaiPerilaku(t *testing.T) {
	app := newDocumentedApp(t)
	for path, operations := range readSwaggerDoc(t, app).Paths {
		for method, operation := range operations {
			method = strings.ToUpper(method)
			t.Run(method+" "+path, func(t *testing.T) {
				url := basePath + strings.ReplaceAll(path, "{id}", "64b7f0c2a1b2c3d4e5f60718")
				req := httptest.NewRequest(method, url, strings.NewReader("{}"))
				req.Header.Set("Content-Type", "application/json")
				res, err := app.Test(req)
				if err != nil {
					t.Fatal(err)
				}
				defer res.Body.Close()

				if needsLogin := res.StatusCode == 401; needsLogin != (len(operation.Security) > 0) {
					t.Errorf("tanpa token dijawab %d, tetapi @Security di anotasinya: %v", res.StatusCode, operation.Security)
				}
				if _, marked := operation.Responses["501"]; marked != (res.StatusCode == 501) {
					t.Errorf("dijawab %d, tetapi status 501 di anotasinya: %v", res.StatusCode, marked)
				}
			})
		}
	}
}

func TestSwaggerUI(t *testing.T) {
	get := func(app *fiber.App) (int, string) {
		res, err := app.Test(httptest.NewRequest("GET", "/swagger/index.html", nil))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		body, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		return res.StatusCode, string(body)
	}

	if status, body := get(newDocumentedApp(t)); status != 200 || !strings.Contains(body, "swagger-ui") {
		t.Errorf("Swagger menyala: dapat %d, ingin 200 berisi halaman Swagger UI", status)
	}
	off := fiber.New()
	Register(off, Services{})
	if status, _ := get(off); status != 404 {
		t.Errorf("Swagger mati: dapat %d, ingin 404", status)
	}
}
