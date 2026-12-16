package middleware

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

// RequirePermission hanya meloloskan pengguna yang role-nya punya permission itu.
// Middleware ini harus dipasang setelah RequireAuth. Tanpa pengguna di context
// jawabannya 401, bukan 403, karena penyebabnya belum login.
func RequirePermission(authorizer *helper.Authorizer, permission string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user, ok := helper.CurrentUser(c)
		if !ok {
			return helper.Unauthorized("login diperlukan")
		}
		if !authorizer.Can(user.Role, permission) {
			return helper.Forbidden("tidak punya izin untuk aksi ini")
		}
		return c.Next()
	}
}
