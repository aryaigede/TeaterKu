package config

import (
	"log/slog"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
	"github.com/aryaigede/TeaterKu/middleware"
)

// NewApp membuat aplikasi Fiber beserta middleware umum. Route dipasang terpisah
// oleh package route.
func NewApp(env Env, logger *slog.Logger) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:               "TeaterKu",
		DisableStartupMessage: true,
		ErrorHandler:          newErrorResponder(logger),
		ReadTimeout:           10 * time.Second,
		WriteTimeout:          10 * time.Second,
		IdleTimeout:           60 * time.Second,
	})
	middleware.Register(app, logger, env.AllowedOrigins)
	return app
}

// newErrorResponder adalah satu-satunya tempat error diubah menjadi respons.
// Penyebab aslinya dicatat di log dan tidak dikirim ke client.
func newErrorResponder(logger *slog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		appErr := helper.ToAppError(err)
		logger.LogAttrs(c.UserContext(), middleware.LogLevel(appErr.Status), "request gagal",
			slog.String("request_id", helper.RequestID(c)),
			slog.Int("status", appErr.Status),
			slog.String("code", appErr.Code),
			slog.String("error", appErr.Error()),
		)
		return helper.Fail(c, appErr)
	}
}
