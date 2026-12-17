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
	// Pengganti middleware.RequireAuth. Pemeriksaan token dan permission diuji
	// di package middleware dan route.
	app.Use(func(c *fiber.Ctx) error {
		if token, found := strings.CutPrefix(c.Get("Authorization"), "Bearer "); found {
			if user, err := jwtMgr.ParseAccessToken(token); err == nil {
				helper.SetAuthUser(c, user)
			}
		}
		return c.Next()
	})
	app.Post("/auth/register", authSvc.Register)
	app.Post("/auth/login", authSvc.Login)
	app.Post("/auth/refresh", authSvc.Refresh)
	app.Post("/auth/logout", authSvc.Logout)
	app.Get("/auth/me", authSvc.Me)
	app.Get("/users", userSvc.List)
	app.Patch("/users/:id/role", userSvc.ChangeRole)

	return app, users, tokens, jwtMgr
}

// authCall mengirim satu request JSON. token kosong berarti belum login.
func authCall(t *testing.T, app *fiber.App, method, path, body, token string) (int, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := app.Test(req, -1) // bcrypt bisa lebih lama dari batas bawaan 1 detik
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(raw)
}

// registerAndLogin membuat akun fina lalu mengembalikan token hasil login-nya.
func registerAndLogin(t *testing.T, app *fiber.App) model.TokenPair {
	t.Helper()
	status, body := authCall(t, app, "POST", "/auth/register",
		`{"username":"fina","email":"fina@example.com","password":"password123"}`, "")
	if status != http.StatusCreated {
		t.Fatalf("register: dapat %d %s", status, body)
	}
	status, body = authCall(t, app, "POST", "/auth/login", `{"email":"fina@example.com","password":"password123"}`, "")
	if status != http.StatusOK {
		t.Fatalf("login: dapat %d %s", status, body)
	}
	var payload struct {
		Data model.TokenPair `json:"data"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		t.Fatal(err)
	}
	return payload.Data
}

func TestRegisterSelaluMenjadiUser(t *testing.T) {
	app, users, _, _ := newAuthTestApp(t)
	status, body := authCall(t, app, "POST", "/auth/register",
		`{"username":"nakal","email":"nakal@example.com","password":"password123","role":"admin"}`, "")
	if status != http.StatusCreated {
		t.Fatalf("dapat %d %s", status, body)
	}
	if len(users.users) != 1 {
		t.Fatalf("ingin 1 user tersimpan, dapat %d", len(users.users))
	}
	for _, user := range users.users {
		if user.Role != "user" || !user.IsActive {
			t.Errorf("pendaftar harus user aktif, dapat %+v", user)
		}
		if user.PasswordHash == "password123" || !helper.CheckPassword(user.PasswordHash, "password123") {
			t.Error("password harus disimpan sebagai hash bcrypt")
		}
		if strings.Contains(body, user.PasswordHash) {
			t.Errorf("hash password ikut terkirim: %s", body)
		}
	}
}

func TestRegisterDitolak(t *testing.T) {
	app, _, _, _ := newAuthTestApp(t)
	registerAndLogin(t, app)
	tests := []struct {
		name, body string
		status     int
		contains   string
	}{
		{"username sudah dipakai", `{"username":"FINA","email":"lain@example.com","password":"password123"}`, 409, helper.CodeConflict},
		{"email sudah dipakai", `{"username":"lain","email":"FINA@example.com","password":"password123"}`, 409, helper.CodeConflict},
		{"username pendek ditutupi spasi", `{"username":"  a  ","email":"a@example.com","password":"password123"}`, 422, `"username"`},
		{"password lebih dari 72 byte", `{"username":"beni","email":"b@example.com","password":"` + strings.Repeat("é", 40) + `"}`, 422, `"password"`},
		{"JSON rusak", `{"username":`, 400, helper.CodeBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := authCall(t, app, "POST", "/auth/register", tt.body, "")
			if status != tt.status || !strings.Contains(body, tt.contains) {
				t.Errorf("dapat %d %s, ingin %d %s", status, body, tt.status, tt.contains)
			}
		})
	}
}

func TestLoginDitolakDenganPesanYangSama(t *testing.T) {
	app, users, _, _ := newAuthTestApp(t)
	registerAndLogin(t, app)

	wrongStatus, wrongBody := authCall(t, app, "POST", "/auth/login", `{"email":"fina@example.com","password":"salah1234"}`, "")
	unknownStatus, unknownBody := authCall(t, app, "POST", "/auth/login", `{"email":"tidakada@example.com","password":"password123"}`, "")
	for id, user := range users.users {
		user.IsActive = false
		users.users[id] = user
	}
	inactiveStatus, inactiveBody := authCall(t, app, "POST", "/auth/login", `{"email":"fina@example.com","password":"password123"}`, "")

	if wrongStatus != 401 || unknownStatus != 401 || inactiveStatus != 401 {
		t.Errorf("ingin 401 semua, dapat password salah %d, email asing %d, akun nonaktif %d",
			wrongStatus, unknownStatus, inactiveStatus)
	}
	// Pesan yang berbeda akan memberi tahu penebak email mana yang terdaftar.
	if wrongBody != unknownBody || wrongBody != inactiveBody {
		t.Errorf("pesan harus sama:\n%s\n%s\n%s", wrongBody, unknownBody, inactiveBody)
	}
}

func TestRefreshAkunNonaktifDitolak(t *testing.T) {
	app, users, _, _ := newAuthTestApp(t)
	pair := registerAndLogin(t, app)
	for id, user := range users.users {
		user.IsActive = false
		users.users[id] = user
	}
	if status, body := authCall(t, app, "POST", "/auth/refresh", `{"refresh_token":"`+pair.RefreshToken+`"}`, ""); status != 401 {
		t.Errorf("ingin 401, dapat %d %s", status, body)
	}
}

func TestLogoutMencabutRefreshToken(t *testing.T) {
	app, _, _, _ := newAuthTestApp(t)
	pair := registerAndLogin(t, app)
	body := `{"refresh_token":"` + pair.RefreshToken + `"}`
	if status, raw := authCall(t, app, "POST", "/auth/logout", body, ""); status != 200 {
		t.Fatalf("logout: ingin 200, dapat %d %s", status, raw)
	}
	if status, raw := authCall(t, app, "POST", "/auth/refresh", body, ""); status != 401 {
		t.Errorf("refresh setelah logout: ingin 401, dapat %d %s", status, raw)
	}
}

func TestChangeRole(t *testing.T) {
	app, users, _, jwtMgr := newAuthTestApp(t)
	const adminID, otherID = "65f0000000000000000000aa", "65f0000000000000000000bb"
	users.users[adminID] = model.User{ID: adminID, Username: "admin", Role: "admin", IsActive: true}
	users.users[otherID] = model.User{ID: otherID, Username: "budi", Role: "user", IsActive: true}
	token, err := jwtMgr.GenerateAccessToken(adminID, "admin")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name, id, body, token string
		status                int
	}{
		{"role sendiri", adminID, `{"role":"user"}`, token, 403},
		{"role sendiri dengan id huruf besar", strings.ToUpper(adminID), `{"role":"user"}`, token, 403},
		{"belum login", otherID, `{"role":"admin"}`, "", 401},
		{"role tidak dikenal", otherID, `{"role":"raja"}`, token, 422},
		{"role kosong", otherID, `{"role":" "}`, token, 422},
		{"user tidak ada", "65f0000000000000000000cc", `{"role":"admin"}`, token, 404},
		{"user lain", otherID, `{"role":"admin"}`, token, 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if status, body := authCall(t, app, "PATCH", "/users/"+tt.id+"/role", tt.body, tt.token); status != tt.status {
				t.Errorf("dapat %d %s, ingin %d", status, body, tt.status)
			}
		})
	}
	if users.users[adminID].Role != "admin" || users.users[otherID].Role != "admin" {
		t.Errorf("hasil akhir salah: admin %q, budi %q", users.users[adminID].Role, users.users[otherID].Role)
	}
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
