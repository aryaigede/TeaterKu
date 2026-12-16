package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
)

// registerAuth memetakan URL autentikasi. Pemeriksaan login untuk /auth/me
// dipasang di sini setelah fitur auth selesai (T30b).
func registerAuth(api fiber.Router, auth *service.AuthService) {
	api.Post("/auth/register", auth.Register)
	api.Post("/auth/login", auth.Login)
	api.Post("/auth/refresh", auth.Refresh)
	api.Post("/auth/logout", auth.Logout)
	api.Get("/auth/me", auth.Me)
}
