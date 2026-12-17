package route

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
)

type stubGenreRepo struct {
	repository.GenreRepository
}

func (stubGenreRepo) FindAll(context.Context) ([]model.Genre, error) {
	return []model.Genre{}, nil
}

func (stubGenreRepo) BeginDelete(context.Context, string) error {
	return repository.ErrInvalidID
}

// TestGenreRoutesAuthAndRegistration memastikan GET /genres publik dan endpoint
// pengelolaan genre (POST/PUT/DELETE) menuntut login serta permission genre:manage.
func TestGenreRoutesAuthAndRegistration(t *testing.T) {
	tokens, err := helper.NewJWTManager("0123456789abcdef0123456789abcdef", "teaterku", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	authorizer := helper.NewAuthorizer(map[string][]string{
		"admin": {helper.PermGenreManage},
		"user":  {},
	})

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error { return helper.Fail(c, helper.ToAppError(err)) },
	})
	Register(app, Services{
		Genre:      service.NewGenreService(stubGenreRepo{}, nil),
		Tokens:     tokens,
		Authorizer: authorizer,
	})

	// GET /genres harus tetap publik.
	res, err := app.Test(httptest.NewRequest("GET", "/api/v1/genres", nil))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != fiber.StatusOK {
		t.Fatalf("GET /genres: dapat %d, ingin 200", res.StatusCode)
	}

	adminToken, err := tokens.GenerateAccessToken("65f000000000000000000001", "admin")
	if err != nil {
		t.Fatal(err)
	}
	userToken, err := tokens.GenerateAccessToken("65f000000000000000000002", "user")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		method       string
		path         string
		adminStatus  int
	}{
		{"POST", "/api/v1/genres", fiber.StatusBadRequest},
		{"PUT", "/api/v1/genres/64b7f0c2a1b2c3d4e5f60701", fiber.StatusBadRequest},
		{"DELETE", "/api/v1/genres/id-salah-format", fiber.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			// Tanpa token -> 401.
			r1, err := app.Test(httptest.NewRequest(tt.method, tt.path, nil))
			if err != nil {
				t.Fatal(err)
			}
			r1.Body.Close()
			if r1.StatusCode != fiber.StatusUnauthorized {
				t.Errorf("tanpa token: dapat %d, ingin 401", r1.StatusCode)
			}

			// Role tanpa genre:manage -> 403.
			reqUser := httptest.NewRequest(tt.method, tt.path, nil)
			reqUser.Header.Set("Authorization", "Bearer "+userToken)
			r2, err := app.Test(reqUser)
			if err != nil {
				t.Fatal(err)
			}
			r2.Body.Close()
			if r2.StatusCode != fiber.StatusForbidden {
				t.Errorf("tanpa genre:manage: dapat %d, ingin 403", r2.StatusCode)
			}

			// Role dengan genre:manage -> lolos ke service dan bukan 501.
			reqAdmin := httptest.NewRequest(tt.method, tt.path, nil)
			reqAdmin.Header.Set("Authorization", "Bearer "+adminToken)
			r3, err := app.Test(reqAdmin)
			if err != nil {
				t.Fatal(err)
			}
			defer r3.Body.Close()
			body, err := io.ReadAll(r3.Body)
			if err != nil {
				t.Fatal(err)
			}
			if r3.StatusCode != tt.adminStatus || strings.Contains(string(body), helper.CodeNotImplemented) {
				t.Errorf("dengan genre:manage: dapat %d %s, ingin %d dan bukan 501", r3.StatusCode, body, tt.adminStatus)
			}
		})
	}
}
