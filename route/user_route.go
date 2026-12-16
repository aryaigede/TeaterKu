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
	if tokens != nil && authorizer != nil {
		api.Get("/users",
			middleware.RequireAuth(tokens),
			middleware.RequirePermission(authorizer, helper.PermUserList),
			users.List,
		)
		api.Patch("/users/:id/role",
			middleware.RequireAuth(tokens),
			middleware.RequirePermission(authorizer, helper.PermRoleAssign),
			users.ChangeRole,
		)
		return
	}
	api.Get("/users", users.List)
	api.Patch("/users/:id/role", users.ChangeRole)
}
