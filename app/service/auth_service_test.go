package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/helper"
)

type fakeAuthUserRepo struct {
	users map[string]model.User
	bySeq int
}

func newFakeAuthUserRepo() *fakeAuthUserRepo {
	return &fakeAuthUserRepo{users: make(map[string]model.User)}
}

func (f *fakeAuthUserRepo) Create(_ context.Context, u model.User) (model.User, error) {
	for _, existing := range f.users {
		if strings.EqualFold(existing.Email, u.Email) || strings.EqualFold(existing.Username, u.Username) {
			return model.User{}, repository.ErrDuplicate
		}
	}
	f.bySeq++
	u.ID = "65f00000000000000000000" + string(rune('0'+f.bySeq))
	u.CreatedAt = time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	f.users[u.ID] = u
	return u, nil
}

func (f *fakeAuthUserRepo) FindByID(_ context.Context, id string) (model.User, error) {
	u, ok := f.users[id]
	if !ok {
		return model.User{}, repository.ErrNotFound
	}
	return u, nil
}

func (f *fakeAuthUserRepo) FindByEmail(_ context.Context, email string) (model.User, error) {
	for _, u := range f.users {
		if strings.EqualFold(u.Email, email) {
			return u, nil
		}
	}
	return model.User{}, repository.ErrNotFound
}

func (f *fakeAuthUserRepo) FindAll(_ context.Context, _ model.UserFilter) ([]model.User, bool, error) {
	out := make([]model.User, 0, len(f.users))
	for _, u := range f.users {
		out = append(out, u)
	}
	return out, false, nil
}

func (f *fakeAuthUserRepo) UpdateRole(_ context.Context, id, role string) (model.User, error) {
	u, ok := f.users[id]
	if !ok {
		return model.User{}, repository.ErrNotFound
	}
	u.Role = role
	f.users[id] = u
	return u, nil
}

type fakeAuthTokenRepo struct {
	byHash map[string]model.RefreshToken
}

func newFakeAuthTokenRepo() *fakeAuthTokenRepo {
	return &fakeAuthTokenRepo{byHash: make(map[string]model.RefreshToken)}
}

func (f *fakeAuthTokenRepo) Create(_ context.Context, tok model.RefreshToken) error {
	f.byHash[tok.TokenHash] = tok
	return nil
}

func (f *fakeAuthTokenRepo) Revoke(_ context.Context, tokenHash string, now time.Time) (model.RefreshToken, error) {
	tok, ok := f.byHash[tokenHash]
	if !ok || tok.RevokedAt != nil || !tok.ExpiresAt.After(now) {
		return model.RefreshToken{}, repository.ErrNotFound
	}
	revokedTime := now
	tok.RevokedAt = &revokedTime
	f.byHash[tokenHash] = tok
	return tok, nil
}

type fakeAuthRoleRepo struct {
	roles map[string]model.Role
}

func (f *fakeAuthRoleRepo) FindByID(_ context.Context, id string) (model.Role, error) {
	r, ok := f.roles[id]
	if !ok {
		return model.Role{}, repository.ErrNotFound
	}
	return r, nil
}

func newAuthTestApp(t *testing.T) (*fiber.App, *fakeAuthUserRepo, *fakeAuthTokenRepo, *helper.JWTManager) {
	t.Helper()
	jwtMgr, err := helper.NewJWTManager("0123456789abcdef0123456789abcdef", "teaterku", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	users := newFakeAuthUserRepo()
	tokens := newFakeAuthTokenRepo()
	roles := &fakeAuthRoleRepo{
		roles: map[string]model.Role{
			"user":  {ID: "user", Permissions: []string{}},
			"admin": {ID: "admin", Permissions: []string{helper.PermMovieManage, helper.PermUserList, helper.PermRoleAssign}},
		},
	}
	authSvc := NewAuthService(users, tokens, roles, AuthConfig{
		JWTManager: jwtMgr,
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 7 * 24 * time.Hour,
	})
	userSvc := NewUserService(users, roles)

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return helper.Fail(c, helper.ToAppError(err))
		},
	})
	app.Post("/auth/register", authSvc.Register)
	app.Post("/auth/login", authSvc.Login)
	app.Post("/auth/refresh", authSvc.Refresh)
	app.Post("/auth/logout", authSvc.Logout)
	app.Get("/auth/me", func(c *fiber.Ctx) error {
		if hdr := c.Get("Authorization"); strings.HasPrefix(hdr, "Bearer ") {
			u, err := jwtMgr.ParseAccessToken(strings.TrimPrefix(hdr, "Bearer "))
			if err == nil {
				helper.SetAuthUser(c, u)
			}
		}
		return authSvc.Me(c)
	})
	app.Get("/users", userSvc.List)
	app.Patch("/users/:id/role", userSvc.ChangeRole)

	return app, users, tokens, jwtMgr
}

func TestAuthRegisterLoginRefreshLogoutAndMe(t *testing.T) {
	app, _, _, _ := newAuthTestApp(t)

	regBody := `{"username":"fina","email":"fina@example.com","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(regBody))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(res.Body)
		t.Fatalf("register status = %d, body = %s", res.StatusCode, raw)
	}

	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{"email":"FINA@example.com","password":"password123"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRes, err := app.Test(loginReq)
	if err != nil {
		t.Fatal(err)
	}
	defer loginRes.Body.Close()
	if loginRes.StatusCode != http.StatusOK {
		t.Fatalf("login status = %d", loginRes.StatusCode)
	}

	var loginPayload struct {
		Data model.TokenPair `json:"data"`
	}
	if err := json.NewDecoder(loginRes.Body).Decode(&loginPayload); err != nil {
		t.Fatal(err)
	}
	if loginPayload.Data.AccessToken == "" || loginPayload.Data.RefreshToken == "" {
		t.Fatalf("token pair kosong: %+v", loginPayload.Data)
	}

	meReq := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+loginPayload.Data.AccessToken)
	meRes, err := app.Test(meReq)
	if err != nil {
		t.Fatal(err)
	}
	defer meRes.Body.Close()
	if meRes.StatusCode != http.StatusOK {
		t.Fatalf("me status = %d", meRes.StatusCode)
	}

	refreshReq := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(`{"refresh_token":"`+loginPayload.Data.RefreshToken+`"}`))
	refreshReq.Header.Set("Content-Type", "application/json")
	refreshRes, err := app.Test(refreshReq)
	if err != nil {
		t.Fatal(err)
	}
	defer refreshRes.Body.Close()
	if refreshRes.StatusCode != http.StatusOK {
		t.Fatalf("refresh pertama gagal: %d", refreshRes.StatusCode)
	}

	replayReq := httptest.NewRequest(http.MethodPost, "/auth/refresh", strings.NewReader(`{"refresh_token":"`+loginPayload.Data.RefreshToken+`"}`))
	replayReq.Header.Set("Content-Type", "application/json")
	replayRes, err := app.Test(replayReq)
	if err != nil {
		t.Fatal(err)
	}
	defer replayRes.Body.Close()
	if replayRes.StatusCode != http.StatusUnauthorized {
		t.Fatalf("replay refresh harus 401, dapat %d", replayRes.StatusCode)
	}

	logoutReq := httptest.NewRequest(http.MethodPost, "/auth/logout", strings.NewReader(`{"refresh_token":"`+loginPayload.Data.RefreshToken+`"}`))
	logoutReq.Header.Set("Content-Type", "application/json")
	logoutRes, err := app.Test(logoutReq)
	if err != nil {
		t.Fatal(err)
	}
	defer logoutRes.Body.Close()
	if logoutRes.StatusCode != http.StatusOK {
		t.Fatalf("logout harus 200, dapat %d", logoutRes.StatusCode)
	}
}
