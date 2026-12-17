// Package config merakit aplikasi: konfigurasi, logger, dan Fiber.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

const minJWTSecretLength = 32

// Env berisi konfigurasi yang sudah diperiksa dan siap dipakai.
type Env struct {
	AppPort       int
	Location      *time.Location
	LogLevel      slog.Level
	MongoURI      string
	MongoDatabase string
	MongoMaxPool  uint64
	JWTSecret     string
	JWTIssuer     string
	JWTAccessTTL  time.Duration
	JWTRefreshTTL time.Duration
	// SeedAdmin hanya dipakai -role=seed, jadi boleh kosong.
	SeedAdmin      SeedAdmin
	AllowedOrigins []string
	SwaggerEnabled bool
}

// SeedAdmin adalah akun admin pertama yang dibuat seeder.
type SeedAdmin struct {
	Username string
	Email    string
	Password string
}

// LoadEnv membaca .env (kalau ada) lalu environment variable. Variabel yang
// sudah ada di environment tidak ditimpa isi .env. Semua kesalahan dilaporkan
// sekaligus supaya bisa diperbaiki dalam satu kali jalan.
func LoadEnv() (Env, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		// Error aslinya tidak diteruskan karena bisa memuat potongan isi .env.
		return Env{}, errors.New("file .env tidak bisa dibaca, periksa formatnya")
	}

	var env Env
	var problems []error
	var err error

	env.AppPort, err = strconv.Atoi(getEnv("APP_PORT", "3000"))
	if err != nil || env.AppPort < 1 || env.AppPort > 65535 {
		problems = append(problems, errors.New("APP_PORT harus angka 1 sampai 65535"))
	}

	env.Location, err = time.LoadLocation(getEnv("APP_TIMEZONE", "Asia/Jakarta"))
	if err != nil {
		problems = append(problems, fmt.Errorf("APP_TIMEZONE tidak dikenal: %w", err))
	}

	if err = env.LogLevel.UnmarshalText([]byte(getEnv("LOG_LEVEL", "info"))); err != nil {
		problems = append(problems, errors.New("LOG_LEVEL harus debug, info, warn, atau error"))
	}

	env.MongoURI = getEnv("MONGO_URI", "mongodb://localhost:27017")
	env.MongoDatabase = getEnv("MONGO_DATABASE", "teaterku")
	// Nol ditolak karena oleh driver dianggap "tanpa batas".
	env.MongoMaxPool, err = strconv.ParseUint(getEnv("MONGO_MAX_POOL", "20"), 10, 16)
	if err != nil || env.MongoMaxPool < 1 {
		problems = append(problems, errors.New("MONGO_MAX_POOL harus angka 1 sampai 65535"))
	}

	env.JWTSecret = getEnv("JWT_SECRET", "")
	if len(env.JWTSecret) < minJWTSecretLength {
		problems = append(problems, fmt.Errorf(
			"JWT_SECRET minimal %d karakter acak, buat dengan: openssl rand -hex 32", minJWTSecretLength))
	}

	env.JWTIssuer = getEnv("JWT_ISSUER", "teaterku")

	// Batas atas mencegah salah ketik membuat token berlaku sangat lama.
	accessMinutes, err := getInt("JWT_ACCESS_TTL_MINUTES", 15, 1440)
	if err != nil {
		problems = append(problems, err)
	}
	env.JWTAccessTTL = time.Duration(accessMinutes) * time.Minute

	refreshDays, err := getInt("JWT_REFRESH_TTL_DAYS", 7, 90)
	if err != nil {
		problems = append(problems, err)
	}
	env.JWTRefreshTTL = time.Duration(refreshDays) * 24 * time.Hour

	env.SeedAdmin = SeedAdmin{
		Username: getEnv("SEED_ADMIN_USERNAME", "admin"),
		Email:    getEnv("SEED_ADMIN_EMAIL", ""),
		// Password tidak dipangkas spasinya, supaya sama persis dengan yang
		// nanti diketik saat login.
		Password: os.Getenv("SEED_ADMIN_PASSWORD"),
	}

	env.AllowedOrigins, err = parseOrigins(getEnv("ALLOWED_ORIGINS", ""))
	if err != nil {
		problems = append(problems, err)
	}

	env.SwaggerEnabled, err = strconv.ParseBool(getEnv("SWAGGER_ENABLED", "false"))
	if err != nil {
		problems = append(problems, errors.New("SWAGGER_ENABLED harus true atau false"))
	}

	if len(problems) > 0 {
		return Env{}, errors.Join(problems...)
	}
	return env, nil
}

// getEnv menganggap nilai kosong sama dengan tidak diisi.
func getEnv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

// getInt membaca angka 1 sampai limit.
func getInt(key string, fallback, limit int) (int, error) {
	value, err := strconv.Atoi(getEnv(key, strconv.Itoa(fallback)))
	if err != nil || value < 1 || value > limit {
		return 0, fmt.Errorf("%s harus angka 1 sampai %d", key, limit)
	}
	return value, nil
}

// parseOrigins memecah daftar origin yang dipisah koma. Formatnya diperiksa di
// sini karena middleware CORS milik Fiber akan panic bila origin-nya salah.
func parseOrigins(raw string) ([]string, error) {
	var origins []string
	for _, item := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(item)
		if origin == "" {
			continue
		}
		parsed, err := url.Parse(origin)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") ||
			parsed.Host == "" || origin != parsed.Scheme+"://"+parsed.Host {
			return nil, fmt.Errorf("ALLOWED_ORIGINS berisi %q, contoh yang benar: http://localhost:5173", origin)
		}
		origins = append(origins, origin)
	}
	return origins, nil
}
