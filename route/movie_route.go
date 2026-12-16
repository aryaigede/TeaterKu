package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
	"github.com/aryaigede/TeaterKu/middleware"
)

// registerMovie memetakan URL film. Endpoint baca publik, sedangkan tambah,
// ubah, dan hapus dijaga permission movie:manage.
func registerMovie(api fiber.Router, movies *service.MovieService, tokens *helper.JWTManager, authorizer *helper.Authorizer) {
	api.Get("/movies", movies.List)
	api.Get("/movies/:id", movies.Detail)

	if tokens != nil && authorizer != nil {
		guard := []fiber.Handler{
			middleware.RequireAuth(tokens),
			middleware.RequirePermission(authorizer, helper.PermMovieManage),
		}
		api.Post("/movies", append(append([]fiber.Handler{}, guard...), movies.Create)...)
		api.Put("/movies/:id", append(append([]fiber.Handler{}, guard...), movies.Replace)...)
		api.Patch("/movies/:id", append(append([]fiber.Handler{}, guard...), movies.Patch)...)
		api.Delete("/movies/:id", append(append([]fiber.Handler{}, guard...), movies.Delete)...)
		return
	}

	api.Post("/movies", movies.Create)
	api.Put("/movies/:id", movies.Replace)
	api.Patch("/movies/:id", movies.Patch)
	api.Delete("/movies/:id", movies.Delete)
}
