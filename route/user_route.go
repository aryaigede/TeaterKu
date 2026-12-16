package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
)

// registerUser memetakan URL pengelolaan pengguna. Pemeriksaan permission
// user:list dan role:assign dipasang di sini setelah fitur auth selesai (T30b).
func registerUser(api fiber.Router, users *service.UserService) {
	api.Get("/users", users.List)
	api.Patch("/users/:id/role", users.ChangeRole)
}
