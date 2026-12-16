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
	AppPort        int
	Location       *time.Location
	LogLevel       slog.Level
	MongoURI       string
	MongoDatabase  string
	MongoMaxPool   uint64
	JWTSecret      string
	AllowedOrigins []string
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

	env.AllowedOrigins, err = parseOrigins(getEnv("ALLOWED_ORIGINS", ""))
	if err != nil {
		problems = append(problems, err)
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
