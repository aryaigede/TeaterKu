package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
)

// registerMovie memetakan URL film. Pemeriksaan permission movie:manage dipasang
// di sini setelah fitur auth selesai.
func registerMovie(api fiber.Router, movies *service.MovieService) {
	api.Get("/movies", movies.List)
	api.Post("/movies", movies.Create)
	api.Get("/movies/:id", movies.Detail)
	api.Put("/movies/:id", movies.Replace)
	api.Patch("/movies/:id", movies.Patch)
	api.Delete("/movies/:id", movies.Delete)
}
