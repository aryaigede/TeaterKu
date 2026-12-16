package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
)

// registerReservation memetakan URL reservasi dan denah kursi. Pemeriksaan login
// dan permission reservation:read:any dipasang di sini setelah fitur auth
// selesai (T30b).
func registerReservation(api fiber.Router, reservations *service.ReservationService) {
	api.Get("/showtimes/:id/seats", reservations.Seats)
	api.Get("/reservations", reservations.List)
	api.Post("/reservations", reservations.Create)
	// Fiber memakai route pertama yang cocok, jadi /mine harus di atas /:id.
	// Kalau terbalik, "mine" dianggap sebagai id.
	api.Get("/reservations/mine", reservations.Mine)
	api.Get("/reservations/:id", reservations.Detail)
	api.Patch("/reservations/:id", reservations.Cancel)
}
