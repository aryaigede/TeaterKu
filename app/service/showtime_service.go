package service

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

// ShowtimeService menerima request tentang jadwal tayang. Masih kerangka: semua
// method menjawab 501 sampai T32b selesai.
type ShowtimeService struct{}

func NewShowtimeService() *ShowtimeService {
	return &ShowtimeService{}
}

// List menangani GET /showtimes?date=&movie_id=.
//
// @Summary Jadwal tayang pada satu tanggal (belum tersedia)
// @Tags jadwal tayang
// @Produce json
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /showtimes [get]
func (s *ShowtimeService) List(c *fiber.Ctx) error {
	return helper.NotImplemented()
}

// Create menangani POST /showtimes.
//
// @Summary Tambah jadwal tayang (belum tersedia)
// @Tags jadwal tayang
// @Produce json
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /showtimes [post]
func (s *ShowtimeService) Create(c *fiber.Ctx) error {
	return helper.NotImplemented()
}

// UpdatePrice menangani PATCH /showtimes/:id. Hanya harga yang boleh diubah.
//
// @Summary Ubah harga jadwal tayang (belum tersedia)
// @Tags jadwal tayang
// @Produce json
// @Param id path string true "Id jadwal tayang" example(6ad56544b40373846866ed4a)
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /showtimes/{id} [patch]
func (s *ShowtimeService) UpdatePrice(c *fiber.Ctx) error {
	return helper.NotImplemented()
}

// Cancel menangani DELETE /showtimes/:id, yaitu membatalkan jadwal.
//
// @Summary Batalkan jadwal tayang (belum tersedia)
// @Tags jadwal tayang
// @Produce json
// @Param id path string true "Id jadwal tayang" example(6ad56544b40373846866ed4a)
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /showtimes/{id} [delete]
func (s *ShowtimeService) Cancel(c *fiber.Ctx) error {
	return helper.NotImplemented()
}
