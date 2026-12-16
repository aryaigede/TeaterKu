package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
)

// registerGenre memetakan URL genre.
func registerGenre(api fiber.Router, genres *service.GenreService) {
	api.Get("/genres", genres.List)
}
