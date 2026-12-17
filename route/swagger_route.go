package route

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"

	_ "github.com/aryaigede/TeaterKu/docs" // mendaftarkan dokumen hasil swag init
)

// RegisterSwagger memasang Swagger UI di /swagger/index.html. Hanya dipanggil
// bila SWAGGER_ENABLED=true, sehingga selain itu alamatnya dijawab 404.
func RegisterSwagger(app *fiber.App) {
	app.Get("/swagger/*", swagger.HandlerDefault)
}
