// Package service berisi aturan bisnis dan penerima request.
package service

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/helper"
)

const pingTimeout = 2 * time.Second

// Pinger dipenuhi oleh database.Mongo. Dengan interface ini, service tidak
// mengenal MongoDB dan bisa diuji tanpa database.
type Pinger interface {
	Ping(ctx context.Context) error
}

// HealthService melaporkan kondisi server dan database.
type HealthService struct {
	database Pinger
}

func NewHealthService(database Pinger) *HealthService {
	return &HealthService{database: database}
}

// Check menangani GET /health.
//
// @Summary Kondisi server dan database
// @Tags sistem
// @Produce json
// @Success 200 {object} model.SuccessResponse{data=model.HealthResponse}
// @Failure 503 {object} model.ErrorResponse "SERVICE_UNAVAILABLE: database tidak bisa dihubungi"
// @Router /health [get]
func (s *HealthService) Check(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(c.UserContext(), pingTimeout)
	defer cancel()

	if err := s.database.Ping(ctx); err != nil {
		return helper.ServiceUnavailable("database tidak bisa dihubungi", err)
	}
	return helper.OK(c, "server berjalan", model.HealthResponse{Database: "up"})
}
