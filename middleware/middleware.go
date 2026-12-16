// Package middleware berisi pemeriksaan yang berjalan sebelum dan sesudah service.
package middleware

import (
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"github.com/aryaigede/TeaterKu/helper"
)

// Register memasang middleware umum. Urutannya penting: request id dibuat dulu
// supaya ikut tercatat, dan penangkap panic berada di dalam access log supaya
// request yang panic tetap tercatat sebagai 500.
func Register(app *fiber.App, logger *slog.Logger, allowedOrigins []string) {
	app.Use(requestid.New())
	app.Use(accessLog(logger))
	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
		StackTraceHandler: func(c *fiber.Ctx, cause any) {
			logger.Error("panic",
				slog.String("request_id", helper.RequestID(c)),
				slog.String("cause", fmt.Sprint(cause)),
				slog.String("stack", string(debug.Stack())),
			)
		},
	}))

	// AllowOrigins kosong oleh Fiber dianggap "*", jadi tanpa daftar origin
	// middleware-nya tidak dipasang sama sekali.
	if len(allowedOrigins) > 0 {
		app.Use(cors.New(cors.Config{
			AllowOrigins:  strings.Join(allowedOrigins, ","),
			AllowMethods:  "GET,POST,PUT,PATCH,DELETE",
			AllowHeaders:  "Content-Type,Authorization",
			ExposeHeaders: "Location,X-Request-ID",
		}))
	}
}

// accessLog mencatat satu baris untuk setiap request. Respons error dibentuk di
// sini, sebelum status dibaca, supaya status di log sama dengan yang diterima
// client. Query string tidak dicatat karena bisa memuat data pribadi.
func accessLog(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		if err := c.Next(); err != nil {
			if err := c.App().ErrorHandler(c, err); err != nil {
				_ = c.SendStatus(fiber.StatusInternalServerError)
			}
		}

		status := c.Response().StatusCode()
		logger.LogAttrs(c.UserContext(), LogLevel(status), "request",
			slog.String("request_id", helper.RequestID(c)),
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Int("status", status),
			slog.Int64("duration_ms", time.Since(start).Milliseconds()),
			slog.String("ip", c.IP()),
		)
		return nil
	}
}

// LogLevel menentukan tingkat log: 5xx ERROR, 4xx WARN, sisanya INFO.
func LogLevel(status int) slog.Level {
	switch {
	case status >= 500:
		return slog.LevelError
	case status >= 400:
		return slog.LevelWarn
	default:
		return slog.LevelInfo
	}
}
