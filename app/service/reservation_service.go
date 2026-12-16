package service

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

// ReservationService menerima request tentang reservasi dan denah kursi. Masih
// kerangka: semua method menjawab 501 sampai T33b selesai.
type ReservationService struct{}

func NewReservationService() *ReservationService {
	return &ReservationService{}
}

// Seats menangani GET /showtimes/:id/seats.
func (s *ReservationService) Seats(*fiber.Ctx) error { return helper.NotImplemented() }

// Create menangani POST /reservations.
func (s *ReservationService) Create(*fiber.Ctx) error { return helper.NotImplemented() }

// Mine menangani GET /reservations/mine, yaitu reservasi milik user yang login.
func (s *ReservationService) Mine(*fiber.Ctx) error { return helper.NotImplemented() }

// Detail menangani GET /reservations/:id.
func (s *ReservationService) Detail(*fiber.Ctx) error { return helper.NotImplemented() }

// Cancel menangani PATCH /reservations/:id.
func (s *ReservationService) Cancel(*fiber.Ctx) error { return helper.NotImplemented() }

// List menangani GET /reservations, yaitu semua reservasi untuk admin.
func (s *ReservationService) List(*fiber.Ctx) error { return helper.NotImplemented() }
