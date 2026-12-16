package service

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

// UserService menerima request pengelolaan pengguna oleh admin. Saat ini masih
// kerangka: setiap handler menjawab 501 sampai T30b mengisinya.
type UserService struct{}

func NewUserService() *UserService { return &UserService{} }

// List menangani GET /users.
func (s *UserService) List(*fiber.Ctx) error { return helper.NotImplemented() }

// ChangeRole menangani PATCH /users/:id/role.
func (s *UserService) ChangeRole(*fiber.Ctx) error { return helper.NotImplemented() }
