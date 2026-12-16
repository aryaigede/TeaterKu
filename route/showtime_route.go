package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
)

// registerShowtime memetakan URL jadwal tayang. GET /showtimes publik; yang lain
// nanti dijaga permission showtime:manage. GET /showtimes/:id/seats didaftarkan
// oleh fitur reservasi (T33a).
func registerShowtime(api fiber.Router, showtimes *service.ShowtimeService) {
	api.Get("/showtimes", showtimes.List)
	api.Post("/showtimes", showtimes.Create)
	api.Patch("/showtimes/:id", showtimes.UpdatePrice)
	api.Delete("/showtimes/:id", showtimes.Cancel)
}
