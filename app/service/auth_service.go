package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/helper"
)

const authOperationTimeout = 5 * time.Second

type AuthUserStore interface {
	Create(ctx context.Context, user model.User) (model.User, error)
	FindByID(ctx context.Context, id string) (model.User, error)
	FindByEmail(ctx context.Context, email string) (model.User, error)
}

type AuthTokenStore interface {
	Create(ctx context.Context, token model.RefreshToken) error
	Revoke(ctx context.Context, tokenHash string, now time.Time) (model.RefreshToken, error)
}

type AuthRoleStore interface {
	FindByID(ctx context.Context, id string) (model.Role, error)
}

type AuthConfig struct {
	JWTManager *helper.JWTManager
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type AuthService struct {
	users  AuthUserStore
	tokens AuthTokenStore
	roles  AuthRoleStore
	cfg    AuthConfig
	now    func() time.Time
}

func NewAuthService(users AuthUserStore, tokens AuthTokenStore, roles AuthRoleStore, cfg AuthConfig) *AuthService {
	return &AuthService{
		users:  users,
		tokens: tokens,
		roles:  roles,
		cfg:    cfg,
		now:    func() time.Time { return time.Now().UTC() },
	}
}

// Register menangani POST /auth/register.
//
// @Summary Daftar akun
// @Description Akun baru selalu mendapat role user.
// @Tags auth
// @Accept json
// @Produce json
// @Param body body model.RegisterRequest true "Data akun"
// @Success 201 {object} model.SuccessResponse{data=model.User}
// @Header 201 {string} Location "Alamat profil, yaitu /api/v1/auth/me"
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: JSON rusak"
// @Failure 409 {object} model.ErrorResponse "CONFLICT: username atau email sudah terdaftar"
// @Failure 415 {object} model.ErrorResponse "UNSUPPORTED_MEDIA_TYPE: Content-Type bukan application/json"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: data akun melanggar aturan, rinciannya di fields"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /auth/register [post]
func (s *AuthService) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}
	if err := validateRegistration(req); err != nil {
		return err
	}

	passwordHash, err := helper.HashPassword(req.Password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), authOperationTimeout)
	defer cancel()

	created, err := s.users.Create(ctx, newRegistrationUser(req, passwordHash))
	if err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return helper.Conflict(helper.CodeConflict, "username atau email sudah terdaftar")
		}
		return err
	}

	return helper.Created(c, "/api/v1/auth/me", "registrasi berhasil", created)
}

// Login menangani POST /auth/login.
//
// @Summary Login
// @Description Salin access_token dari hasilnya, tekan Authorize, lalu isi: Bearer (spasi) access_token.
// @Description Dibatasi 5 kali per menit untuk setiap alamat IP.
// @Tags auth
// @Accept json
// @Produce json
// @Param body body model.LoginRequest true "Email dan password"
// @Success 200 {object} model.SuccessResponse{data=model.TokenPair}
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: JSON rusak"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: email atau password salah"
// @Failure 415 {object} model.ErrorResponse "UNSUPPORTED_MEDIA_TYPE: Content-Type bukan application/json"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: email atau password tidak diisi dengan benar"
// @Failure 429 {object} model.ErrorResponse "TOO_MANY_REQUESTS: terlalu banyak percobaan login"
// @Header 429 {integer} Retry-After "Sisa waktu tunggu dalam detik"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /auth/login [post]
func (s *AuthService) Login(c *fiber.Ctx) error {
	var req model.LoginRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), authOperationTimeout)
	defer cancel()

	user, err := s.users.FindByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.Unauthorized("email atau password salah")
		}
		return err
	}

	if !user.IsActive || !helper.CheckPassword(user.PasswordHash, req.Password) {
		return helper.Unauthorized("email atau password salah")
	}

	pair, err := s.issueTokenPair(ctx, user)
	if err != nil {
		return err
	}

	return helper.OK(c, "login berhasil", pair)
}

// Refresh menangani POST /auth/refresh.
//
// @Summary Perbarui token
// @Description Refresh token hanya bisa dipakai sekali. Hasilnya berisi access token dan refresh token baru.
// @Tags auth
// @Accept json
// @Produce json
// @Param body body model.RefreshTokenRequest true "Refresh token dari login"
// @Success 200 {object} model.SuccessResponse{data=model.TokenPair}
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: JSON rusak"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: refresh token salah, kedaluwarsa, atau sudah dipakai"
// @Failure 415 {object} model.ErrorResponse "UNSUPPORTED_MEDIA_TYPE: Content-Type bukan application/json"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: refresh_token wajib diisi"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /auth/refresh [post]
func (s *AuthService) Refresh(c *fiber.Ctx) error {
	var req model.RefreshTokenRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), authOperationTimeout)
	defer cancel()

	currentTime := s.now()
	revoked, err := s.tokens.Revoke(ctx, hashRefreshToken(req.RefreshToken), currentTime)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.Unauthorized("refresh token tidak valid atau sudah digunakan")
		}
		return err
	}

	user, err := s.users.FindByID(ctx, revoked.UserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.Unauthorized("pengguna tidak ditemukan")
		}
		return err
	}
	if !user.IsActive {
		return helper.Unauthorized("akun tidak aktif")
	}

	pair, err := s.issueTokenPair(ctx, user)
	if err != nil {
		return err
	}

	return helper.OK(c, "token berhasil diperbarui", pair)
}

// Logout menangani POST /auth/logout.
//
// @Summary Logout
// @Description Mencabut refresh token. Token yang sudah tidak berlaku tetap dijawab 200.
// @Tags auth
// @Accept json
// @Produce json
// @Param body body model.RefreshTokenRequest true "Refresh token dari login"
// @Success 200 {object} model.SuccessResponse
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: JSON rusak"
// @Failure 415 {object} model.ErrorResponse "UNSUPPORTED_MEDIA_TYPE: Content-Type bukan application/json"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: refresh_token wajib diisi"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /auth/logout [post]
func (s *AuthService) Logout(c *fiber.Ctx) error {
	var req model.RefreshTokenRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), authOperationTimeout)
	defer cancel()

	if _, err := s.tokens.Revoke(ctx, hashRefreshToken(req.RefreshToken), s.now()); err != nil && !errors.Is(err, repository.ErrNotFound) {
		return err
	}

	return helper.OK(c, "logout berhasil", nil)
}

// Me menangani GET /auth/me.
//
// @Summary Profil saya
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} model.SuccessResponse{data=model.Profile}
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: belum login, atau token salah atau kedaluwarsa"
// @Failure 404 {object} model.ErrorResponse "NOT_FOUND: akun sudah tidak ada"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /auth/me [get]
func (s *AuthService) Me(c *fiber.Ctx) error {
	authUser, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("login diperlukan")
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), authOperationTimeout)
	defer cancel()

	user, err := s.users.FindByID(ctx, authUser.UserID)
	if err != nil {
		return err
	}

	var permissions []string
	if s.roles != nil {
		role, err := s.roles.FindByID(ctx, user.Role)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		if err == nil {
			permissions = role.Permissions
		}
	}
	if permissions == nil {
		permissions = []string{}
	}

	return helper.OK(c, "profil berhasil diambil", model.Profile{
		User:        user,
		Permissions: permissions,
	})
}

func (s *AuthService) issueTokenPair(ctx context.Context, user model.User) (model.TokenPair, error) {
	accessToken, err := s.cfg.JWTManager.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return model.TokenPair{}, fmt.Errorf("membuat access token: %w", err)
	}

	rawRefresh, refreshHash, err := generateRefreshToken()
	if err != nil {
		return model.TokenPair{}, fmt.Errorf("membuat refresh token: %w", err)
	}

	currentTime := s.now()
	if err := s.tokens.Create(ctx, newRefreshTokenRecord(user.ID, refreshHash, currentTime, currentTime.Add(s.cfg.RefreshTTL))); err != nil {
		return model.TokenPair{}, err
	}

	return model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.cfg.AccessTTL.Seconds()),
	}, nil
}
