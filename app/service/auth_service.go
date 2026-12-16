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

func (s *AuthService) Register(c *fiber.Ctx) error {
	var req model.RegisterRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}
	if err := validatePasswordBytes(req.Password); err != nil {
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
