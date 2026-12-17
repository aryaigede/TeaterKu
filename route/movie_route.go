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
	login := middleware.RequireAuth(tokens)
	canManage := middleware.RequirePermission(authorizer, helper.PermMovieManage)

	api.Get("/movies", movies.List)
	api.Get("/movies/:id", movies.Detail)
	api.Post("/movies", login, canManage, movies.Create)
	api.Put("/movies/:id", login, canManage, movies.Replace)
	api.Patch("/movies/:id", login, canManage, movies.Patch)
	api.Delete("/movies/:id", login, canManage, movies.Delete)
}
