package service

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

// StudioService menerima request tentang studio. Masih kerangka: semua method
// menjawab 501 sampai T32b selesai.
type StudioService struct{}

func NewStudioService() *StudioService {
	return &StudioService{}
}

// List menangani GET /studios.
func (s *StudioService) List(c *fiber.Ctx) error {
	return helper.NotImplemented()
}

// Create menangani POST /studios.
func (s *StudioService) Create(c *fiber.Ctx) error {
	return helper.NotImplemented()
}
