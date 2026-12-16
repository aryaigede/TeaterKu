package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
)

// registerStudio memetakan URL studio. Pemeriksaan permission studio:manage
// dipasang di sini setelah fitur auth selesai.
func registerStudio(api fiber.Router, studios *service.StudioService) {
	api.Get("/studios", studios.List)
	api.Post("/studios", studios.Create)
}
