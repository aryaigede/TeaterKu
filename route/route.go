// Package route memetakan URL ke service, tanpa validasi dan aturan bisnis.
package route

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"

	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
)

const (
	loginRateLimitMax    = 5
	loginRateLimitWindow = time.Minute
)

// Services berisi semua service dan dependensi keamanan yang dibutuhkan route.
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
	Tokens      *helper.JWTManager
	Authorizer  *helper.Authorizer
}

// Register memasang semua route di bawah /api/v1. Route yang dijaga selalu
// memakai Tokens dan Authorizer tanpa memeriksa nil: kalau salah satunya lupa
// diisi, request-nya gagal, bukan lolos tanpa pemeriksaan.
func Register(app *fiber.App, services Services) {
	api := app.Group("/api/v1")
	api.Get("/health", services.Health.Check)
	registerAuth(api, services.Auth, services.Tokens)
	registerUser(api, services.User, services.Tokens, services.Authorizer)
	registerGenre(api, services.Genre, services.Tokens, services.Authorizer)
	registerMovie(api, services.Movie, services.Tokens, services.Authorizer)
	registerStudio(api, services.Studio)
	registerShowtime(api, services.Showtime)
	registerReservation(api, services.Reservation)
	registerReport(api, services.Report)
}

// loginLimiter membatasi percobaan login per IP supaya password tidak bisa
// ditebak dengan mencoba terus-menerus.
func loginLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        loginRateLimitMax,
		Expiration: loginRateLimitWindow,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(*fiber.Ctx) error {
			return helper.TooManyRequests("terlalu banyak percobaan login, coba lagi dalam 1 menit")
		},
	})
}
