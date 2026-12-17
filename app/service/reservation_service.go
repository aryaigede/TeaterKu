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
//
// @Summary Denah kursi satu jadwal tayang (belum tersedia)
// @Tags reservasi
// @Produce json
// @Param id path string true "Id jadwal tayang" example(6ad56544b40373846866ed4a)
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /showtimes/{id}/seats [get]
func (s *ReservationService) Seats(*fiber.Ctx) error { return helper.NotImplemented() }

// Create menangani POST /reservations.
//
// @Summary Pesan kursi (belum tersedia)
// @Tags reservasi
// @Produce json
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /reservations [post]
func (s *ReservationService) Create(*fiber.Ctx) error { return helper.NotImplemented() }

// Mine menangani GET /reservations/mine, yaitu reservasi milik user yang login.
//
// @Summary Reservasi saya (belum tersedia)
// @Tags reservasi
// @Produce json
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /reservations/mine [get]
func (s *ReservationService) Mine(*fiber.Ctx) error { return helper.NotImplemented() }

// Detail menangani GET /reservations/:id.
//
// @Summary Detail reservasi (belum tersedia)
// @Tags reservasi
// @Produce json
// @Param id path string true "Id reservasi" example(6ad56544b40373846866ed4a)
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /reservations/{id} [get]
func (s *ReservationService) Detail(*fiber.Ctx) error { return helper.NotImplemented() }

// Cancel menangani PATCH /reservations/:id.
//
// @Summary Batalkan reservasi (belum tersedia)
// @Tags reservasi
// @Produce json
// @Param id path string true "Id reservasi" example(6ad56544b40373846866ed4a)
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /reservations/{id} [patch]
func (s *ReservationService) Cancel(*fiber.Ctx) error { return helper.NotImplemented() }

// List menangani GET /reservations, yaitu semua reservasi untuk admin.
//
// @Summary Semua reservasi (belum tersedia)
// @Tags reservasi
// @Produce json
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /reservations [get]
func (s *ReservationService) List(*fiber.Ctx) error { return helper.NotImplemented() }
