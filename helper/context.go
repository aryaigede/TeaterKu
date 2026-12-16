package helper

import "github.com/gofiber/fiber/v2"

// AuthUser adalah identitas pengguna yang sudah lolos pemeriksaan token.
// UserID berupa string (hex ObjectID), jadi tidak perlu konversi angka.
type AuthUser struct {
	UserID string
	Role   string
}

// authUserKey bertipe pribadi supaya tidak bisa bentrok dengan kunci Locals lain.
type authUserKey struct{}

// SetAuthUser menyimpan pengguna yang sedang login di context request.
func SetAuthUser(c *fiber.Ctx, user AuthUser) {
	c.Locals(authUserKey{}, user)
}

// CurrentUser mengambil pengguna yang sedang login. Nilai kedua false bila
// request belum melewati middleware RequireAuth.
func CurrentUser(c *fiber.Ctx) (AuthUser, bool) {
	user, ok := c.Locals(authUserKey{}).(AuthUser)
	return user, ok
}
