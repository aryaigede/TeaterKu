package service

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

// AuthService menerima request register, login, dan sesi. Saat ini masih
// kerangka: setiap handler menjawab 501 sampai T30b mengisinya.
type AuthService struct{}

func NewAuthService() *AuthService { return &AuthService{} }

// Register menangani POST /auth/register.
func (s *AuthService) Register(*fiber.Ctx) error { return helper.NotImplemented() }

// Login menangani POST /auth/login.
func (s *AuthService) Login(*fiber.Ctx) error { return helper.NotImplemented() }

// Refresh menangani POST /auth/refresh.
func (s *AuthService) Refresh(*fiber.Ctx) error { return helper.NotImplemented() }

// Logout menangani POST /auth/logout.
func (s *AuthService) Logout(*fiber.Ctx) error { return helper.NotImplemented() }

// Me menangani GET /auth/me.
func (s *AuthService) Me(*fiber.Ctx) error { return helper.NotImplemented() }
