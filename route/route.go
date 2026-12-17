// Package route memetakan URL ke service, tanpa validasi dan aturan bisnis.
package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
)

// Services berisi semua service yang dibutuhkan route.
type Services struct {
	Health      *service.HealthService
	Movie       *service.MovieService
	Genre       *service.GenreService
	Auth        *service.AuthService
	User        *service.UserService
	Studio      *service.StudioService
	Showtime    *service.ShowtimeService
	Reservation *service.ReservationService
	Report      *service.ReportService
}

// Register memasang semua route di bawah /api/v1.
func Register(app *fiber.App, services Services) {
	api := app.Group("/api/v1")
	api.Get("/health", services.Health.Check)
	registerAuth(api, services.Auth)
	registerUser(api, services.User)
	registerGenre(api, services.Genre)
	registerMovie(api, services.Movie)
	registerStudio(api, services.Studio)
	registerShowtime(api, services.Showtime)
	registerReservation(api, services.Reservation)
	registerReport(api, services.Report)
}
