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
//
// @Summary Daftar studio (belum tersedia)
// @Tags studio
// @Produce json
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /studios [get]
func (s *StudioService) List(c *fiber.Ctx) error {
	return helper.NotImplemented()
}

// Create menangani POST /studios.
//
// @Summary Tambah studio (belum tersedia)
// @Tags studio
// @Produce json
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /studios [post]
func (s *StudioService) Create(c *fiber.Ctx) error {
	return helper.NotImplemented()
}
