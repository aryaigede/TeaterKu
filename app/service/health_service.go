// Package service berisi aturan bisnis dan penerima request.
package service

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

// HealthService melaporkan kondisi server. Pemeriksaan MongoDB menyusul di T11.
type HealthService struct{}

func NewHealthService() *HealthService {
	return &HealthService{}
}

// Check menangani GET /health.
func (s *HealthService) Check(c *fiber.Ctx) error {
	return helper.OK(c, "server berjalan", nil)
}
