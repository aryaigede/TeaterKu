// TeaterKu adalah backend reservasi tiket bioskop.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // data zona waktu, karena image Alpine tidak membawanya

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/app/service"
	"github.com/aryaigede/TeaterKu/config"
	"github.com/aryaigede/TeaterKu/database"
	"github.com/aryaigede/TeaterKu/helper"
	"github.com/aryaigede/TeaterKu/route"
)

const shutdownTimeout = 10 * time.Second

const (
	roleAPI  = "api"
	roleSeed = "seed"
)

// Keterangan umum untuk Swagger. Host sengaja tidak diisi, sehingga "Try it out"
// memakai alamat yang sedang dibuka, baik port 3000 maupun port Docker.
//
// @title TeaterKu API
// @version 1.0
// @description Backend reservasi tiket bioskop. Endpoint bertanda gembok butuh login: ambil access_token dari POST /auth/login, tekan Authorize, lalu isi "Bearer" diikuti spasi dan token itu.
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Isi dengan: Bearer (spasi) access_token
func main() {
	role := flag.String("role", roleAPI, "peran proses: api atau seed")
	flag.Parse()

	// os.Exit hanya dipanggil di sini supaya semua defer di run sempat berjalan.
	if err := run(*role); err != nil {
		slog.Error("aplikasi berhenti", "error", err)
		os.Exit(1)
	}
}

// run menyiapkan konfigurasi, log, dan database, lalu menjalankan peran yang
// dipilih. Kalau database mati, aplikasi berhenti di sini.
func run(role string) error {
	if role != roleAPI && role != roleSeed {
		return fmt.Errorf("role %q tidak dikenal, pilih api atau seed", role)
	}

	env, err := config.LoadEnv()
	if err != nil {
		return fmt.Errorf("konfigurasi: %w", err)
	}

	logger, logFile := config.NewLogger(env.LogLevel)
	defer logFile.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, env.MongoURI, env.MongoDatabase, env.MongoMaxPool)
	if err != nil {
		return err
	}
	defer func() {
		// ctx sudah dibatalkan saat aplikasi berhenti, jadi pakai context baru.
		closeCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := db.Close(closeCtx); err != nil {
			logger.Error("menutup koneksi MongoDB", "error", err)
		}
	}()

	genres := repository.NewGenreRepository(db.DB)
	if err := genres.EnsureIndexes(ctx); err != nil {
		return err
	}
	movies := repository.NewMovieRepository(db.DB)
	if err := movies.EnsureIndexes(ctx); err != nil {
		return err
	}

	users := repository.NewUserRepository(db.DB)
	if err := users.EnsureIndexes(ctx); err != nil {
		return err
	}
	tokens := repository.NewTokenRepository(db.DB)
	if err := tokens.EnsureIndexes(ctx); err != nil {
		return err
	}
	roles := repository.NewRoleRepository(db.DB)

	if role == roleSeed {
		return seed(ctx, seedStores{genres: genres, roles: roles, users: users}, env.SeedAdmin, logger)
	}

	jwtManager, err := helper.NewJWTManager(env.JWTSecret, env.JWTIssuer, env.JWTAccessTTL)
	if err != nil {
		return fmt.Errorf("inisialisasi JWT: %w", err)
	}

	roleList, err := roles.FindAll(ctx)
	if err != nil {
		return fmt.Errorf("memuat daftar role: %w", err)
	}
	if len(roleList) == 0 {
		// Role dibaca sekali di sini, jadi seed yang dijalankan belakangan baru
		// berlaku setelah server dinyalakan ulang.
		logger.Warn("koleksi roles kosong, admin akan ditolak 403: jalankan -role=seed lalu nyalakan ulang server")
	}
	rolePerms := make(map[string][]string, len(roleList))
	for _, r := range roleList {
		rolePerms[r.ID] = r.Permissions
	}
	authorizer := helper.NewAuthorizer(rolePerms)

	authCfg := service.AuthConfig{
		JWTManager: jwtManager,
		AccessTTL:  env.JWTAccessTTL,
		RefreshTTL: env.JWTRefreshTTL,
	}

	app := config.NewApp(env, logger)
	route.Register(app, route.Services{
		Health:      service.NewHealthService(db),
		Movie:       service.NewMovieService(movies, genres),
		Genre:       service.NewGenreService(genres, movies),
		Auth:        service.NewAuthService(users, tokens, roles, authCfg),
		User:        service.NewUserService(users, roles),
		Studio:      service.NewStudioService(),
		Showtime:    service.NewShowtimeService(),
		Reservation: service.NewReservationService(),
		Report:      service.NewReportService(),
		Tokens:      jwtManager,
		Authorizer:  authorizer,
	})
	if env.SwaggerEnabled {
		route.RegisterSwagger(app)
	}
	return serve(ctx, stop, app, env.AppPort, logger)
}

// serve menyalakan server dan menunggu sampai diminta berhenti.
func serve(ctx context.Context, stop context.CancelFunc, app *fiber.App, port int, logger *slog.Logger) error {
	app.Hooks().OnListen(func(fiber.ListenData) error {
		logger.Info("server berjalan", "port", port)
		return nil
	})

	listenErr := make(chan error, 1)
	go func() { listenErr <- app.Listen(fmt.Sprintf(":%d", port)) }()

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
