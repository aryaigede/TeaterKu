package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
)

// registerGenre memetakan URL genre.
// TODO(T30b): pasang middleware permission genre:manage pada POST, PUT, dan
// DELETE setelah fitur auth dan RBAC selesai (RANCANGAN bagian 3 dan 8).
func registerGenre(api fiber.Router, genres *service.GenreService) {
	api.Get("/genres", genres.List)
	api.Post("/genres", genres.Create)
	api.Put("/genres/:id", genres.Replace)
	api.Delete("/genres/:id", genres.Delete)
}
