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
