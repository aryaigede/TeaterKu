package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/helper"
	"github.com/aryaigede/TeaterKu/middleware"
)

// registerUser memetakan URL pengelolaan pengguna dengan permission user:list
// dan role:assign.
func registerUser(api fiber.Router, users *service.UserService, tokens *helper.JWTManager, authorizer *helper.Authorizer) {
	login := middleware.RequireAuth(tokens)
	canList := middleware.RequirePermission(authorizer, helper.PermUserList)
	canAssign := middleware.RequirePermission(authorizer, helper.PermRoleAssign)

	api.Get("/users", login, canList, users.List)
	api.Patch("/users/:id/role", login, canAssign, users.ChangeRole)
}
