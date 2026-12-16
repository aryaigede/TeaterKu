// TeaterKu adalah backend reservasi tiket bioskop.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // data zona waktu, karena image Alpine tidak membawanya

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/config"
	"github.com/aryaigede/TeaterKu/route"
)

const shutdownTimeout = 10 * time.Second

func main() {
	role := flag.String("role", "api", "peran proses: api atau seed")
	flag.Parse()

	// os.Exit hanya dipanggil di sini supaya semua defer di run sempat berjalan.
	if err := run(*role); err != nil {
		slog.Error("aplikasi berhenti", "error", err)
		os.Exit(1)
	}
}

func run(role string) error {
	switch role {
	case "api":
		return serve()
	case "seed":
		return errors.New("role seed belum tersedia")
	default:
		return fmt.Errorf("role %q tidak dikenal, pilih api atau seed", role)
	}
}

// serve menyalakan server dan menunggu sampai diminta berhenti.
func serve() error {
	env, err := config.LoadEnv()
	if err != nil {
		return fmt.Errorf("konfigurasi: %w", err)
	}

	logger, logFile := config.NewLogger(env.LogLevel)
	defer logFile.Close()

	app := config.NewApp(env, logger)
	route.Register(app, route.Services{
		Health: service.NewHealthService(),
	})
	app.Hooks().OnListen(func(fiber.ListenData) error {
		logger.Info("server berjalan", "port", env.AppPort)
		return nil
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listenErr := make(chan error, 1)
	go func() { listenErr <- app.Listen(fmt.Sprintf(":%d", env.AppPort)) }()

	select {
	case err := <-listenErr:
		return fmt.Errorf("menyalakan server: %w", err)
	case <-ctx.Done():
	}

	// Setelah stop, Ctrl+C kedua langsung mematikan proses tanpa menunggu.
	stop()
	logger.Info("server berhenti, menunggu request yang masih berjalan")
	if err := app.ShutdownWithTimeout(shutdownTimeout); err != nil {
		return fmt.Errorf("mematikan server: %w", err)
	}
	logger.Info("server sudah berhenti")
	return nil
}
