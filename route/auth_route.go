package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
	"github.com/aryaigede/TeaterKu/middleware"
)

// registerAuth memetakan URL autentikasi.
func registerAuth(api fiber.Router, auth *service.AuthService, tokens *helper.JWTManager) {
	api.Post("/auth/register", auth.Register)
	api.Post("/auth/login", loginLimiter(), auth.Login)
	api.Post("/auth/refresh", auth.Refresh)
	api.Post("/auth/logout", auth.Logout)

	if tokens != nil {
		api.Get("/auth/me", middleware.RequireAuth(tokens), auth.Me)
		return
	}
	api.Get("/auth/me", auth.Me)
}
