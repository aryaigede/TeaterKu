package config

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// setValidEnv mengisi konfigurasi yang benar, lalu tiap test mengubah satu saja.
func setValidEnv(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir()) // supaya .env milik proyek tidak ikut terbaca
	t.Setenv("APP_PORT", "3000")
	t.Setenv("APP_TIMEZONE", "Asia/Jakarta")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("MONGO_MAX_POOL", "20")
	t.Setenv("JWT_SECRET", strings.Repeat("x", 32))
	t.Setenv("ALLOWED_ORIGINS", "http://localhost:5173")
	t.Setenv("SWAGGER_ENABLED", "false")
}

func TestLoadEnvValid(t *testing.T) {
	setValidEnv(t)
	t.Setenv("APP_PORT", "")
	t.Setenv("ALLOWED_ORIGINS", "http://localhost:5173, https://teaterku.id")

	env, err := LoadEnv()
	if err != nil {
		t.Fatal(err)
	}
	if env.AppPort != 3000 {
		t.Errorf("nilai kosong harus memakai bawaan 3000, dapat %d", env.AppPort)
	}
	if want := []string{"http://localhost:5173", "https://teaterku.id"}; !slices.Equal(env.AllowedOrigins, want) {
		t.Errorf("dapat origin %v, ingin %v", env.AllowedOrigins, want)
	}
}

func TestSwaggerMatiKecualiDinyalakan(t *testing.T) {
	for value, want := range map[string]bool{"": false, "false": false, "true": true} {
		setValidEnv(t)
		t.Setenv("SWAGGER_ENABLED", value)
		env, err := LoadEnv()
		if err != nil {
			t.Fatal(err)
		}
		if env.SwaggerEnabled != want {
			t.Errorf("SWAGGER_ENABLED=%q: dapat %v, ingin %v", value, env.SwaggerEnabled, want)
		}
	}
}

func TestLoadEnvDitolak(t *testing.T) {
	tests := []struct {
		name, key, value string
	}{
		{"port bukan angka", "APP_PORT", "abc"},
		{"port nol", "APP_PORT", "0"},
		{"port terlalu besar", "APP_PORT", "65536"},
		{"zona waktu salah", "APP_TIMEZONE", "Asia/Bandung"},
		{"level log salah", "LOG_LEVEL", "berisik"},
		{"pool nol", "MONGO_MAX_POOL", "0"},
		{"pool negatif", "MONGO_MAX_POOL", "-1"},
		{"pool terlalu besar", "MONGO_MAX_POOL", "65536"},
		{"secret kosong", "JWT_SECRET", ""},
		{"secret 31 karakter", "JWT_SECRET", strings.Repeat("x", 31)},
		{"access ttl nol", "JWT_ACCESS_TTL_MINUTES", "0"},
		{"access ttl terlalu besar", "JWT_ACCESS_TTL_MINUTES", "1441"},
		{"refresh ttl bukan angka", "JWT_REFRESH_TTL_DAYS", "seminggu"},
		{"refresh ttl terlalu besar", "JWT_REFRESH_TTL_DAYS", "91"},
		{"origin tanpa skema", "ALLOWED_ORIGINS", "localhost:5173"},
		{"origin dengan path", "ALLOWED_ORIGINS", "http://localhost:5173/"},
		{"origin bintang", "ALLOWED_ORIGINS", "*"},
		{"swagger bukan true atau false", "SWAGGER_ENABLED", "ya"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(tt.key, tt.value)
			if _, err := LoadEnv(); err == nil || !strings.Contains(err.Error(), tt.key) {
				t.Errorf("error harus menyebut %s, dapat %v", tt.key, err)
			}
		})
	}
}

func TestLoadEnvTidakMembocorkanIsiFile(t *testing.T) {
	setValidEnv(t)
	if err := os.WriteFile(".env", []byte("rahasia-banget tanpa sama dengan\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadEnv(); err == nil || strings.Contains(err.Error(), "rahasia") {
		t.Errorf("harus gagal tanpa memuat isi .env, dapat %v", err)
	}
}
