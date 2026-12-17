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
func (s *ShowtimeService) List(c *fiber.Ctx) error {
	return helper.NotImplemented()
}

// Create menangani POST /showtimes.
func (s *ShowtimeService) Create(c *fiber.Ctx) error {
	return helper.NotImplemented()
}

// UpdatePrice menangani PATCH /showtimes/:id. Hanya harga yang boleh diubah.
func (s *ShowtimeService) UpdatePrice(c *fiber.Ctx) error {
	return helper.NotImplemented()
}

// Cancel menangani DELETE /showtimes/:id, yaitu membatalkan jadwal.
func (s *ShowtimeService) Cancel(c *fiber.Ctx) error {
	return helper.NotImplemented()
}
