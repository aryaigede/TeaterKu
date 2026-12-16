package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

// RequireAuth menolak request tanpa access token yang sah (401). Jika sah,
// identitas pengguna disimpan di context dan bisa dibaca dengan helper.CurrentUser.
func RequireAuth(tokens *helper.JWTManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token, ok := bearerToken(c.Get(fiber.HeaderAuthorization))
		if !ok {
			return helper.Unauthorized("access token diperlukan")
		}

		user, err := tokens.ParseAccessToken(token)
		if err != nil {
			appErr := helper.Unauthorized("access token tidak valid atau sudah kedaluwarsa")
			appErr.Err = err // penyebabnya hanya untuk log
			return appErr
		}

		helper.SetAuthUser(c, user)
		return c.Next()
	}
}

// bearerToken mengambil token dari header "Authorization: Bearer <token>".
// Nama skema tidak membedakan huruf besar dan kecil (RFC 7235).
func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	if token == "" || strings.ContainsAny(token, " \t") {
		return "", false
	}
	return token, true
}
