package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
	"github.com/aryaigede/TeaterKu/middleware"
)

// registerGenre memetakan URL genre. Daftar genre bersifat publik, sedangkan
// tambah, ubah, dan hapus dijaga permission genre:manage.
func registerGenre(api fiber.Router, genres *service.GenreService, tokens *helper.JWTManager, authorizer *helper.Authorizer) {
	login := middleware.RequireAuth(tokens)
	canManage := middleware.RequirePermission(authorizer, helper.PermGenreManage)

	api.Get("/genres", genres.List)
	api.Post("/genres", login, canManage, genres.Create)
	api.Put("/genres/:id", login, canManage, genres.Replace)
	api.Delete("/genres/:id", login, canManage, genres.Delete)
}
