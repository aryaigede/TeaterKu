package helper

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func newTestManager(t *testing.T) *JWTManager {
	t.Helper()
	m, err := NewJWTManager(testSecret, "teaterku", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager error = %v", err)
	}
	return m
}

func TestNewJWTManagerMenolakKonfigurasiSalah(t *testing.T) {
	tests := []struct {
		name, secret, issuer string
		ttl                  time.Duration
	}{
		{"secret kosong", "", "teaterku", time.Minute},
		{"issuer kosong", testSecret, "", time.Minute},
		{"ttl nol", testSecret, "teaterku", 0},
		{"ttl negatif", testSecret, "teaterku", -time.Minute},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewJWTManager(tt.secret, tt.issuer, tt.ttl); err == nil {
				t.Error("seharusnya error")
			}
		})
	}
}

func TestTokenBolakBalik(t *testing.T) {
	m := newTestManager(t)
	token, err := m.GenerateAccessToken("6ad56544b40373846866ed4a", "admin")
	if err != nil {
		t.Fatalf("GenerateAccessToken error = %v", err)
	}
	user, err := m.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("ParseAccessToken error = %v", err)
	}
	if user.UserID != "6ad56544b40373846866ed4a" || user.Role != "admin" {
		t.Errorf("user = %+v", user)
	}
}

func TestGenerateAccessTokenMenolakInputKosong(t *testing.T) {
	m := newTestManager(t)
	if _, err := m.GenerateAccessToken("", "admin"); err == nil {
		t.Error("userID kosong seharusnya error")
	}
	if _, err := m.GenerateAccessToken("abc", ""); err == nil {
		t.Error("role kosong seharusnya error")
	}
}

func TestParseAccessTokenMenolak(t *testing.T) {
	m := newTestManager(t)
	valid, _ := m.GenerateAccessToken("u1", "user")

	// Token valid yang satu karakter tanda tangannya diubah.
	parts := strings.Split(valid, ".")
	sig := []byte(parts[2])
	if sig[0] == 'A' {
		sig[0] = 'B'
	} else {
		sig[0] = 'A'
	}
	tampered := parts[0] + "." + parts[1] + "." + string(sig)

	// Token kedaluwarsa: diterbitkan dua jam lalu, berlaku 15 menit.
	past := newTestManager(t)
	past.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	expired, _ := past.GenerateAccessToken("u1", "user")

	// Token dari secret dan penerbit lain.
	otherSecret, _ := NewJWTManager("ffffffffffffffffffffffffffffffff", "teaterku", time.Hour)
	otherIssuer, _ := NewJWTManager(testSecret, "orang-lain", time.Hour)
	fromOtherSecret, _ := otherSecret.GenerateAccessToken("u1", "user")
	fromOtherIssuer, _ := otherIssuer.GenerateAccessToken("u1", "user")

	// Token tanpa tanda tangan (alg "none") yang mengaku admin.
	noneToken, _ := jwt.NewWithClaims(jwt.SigningMethodNone, accessClaims{
		Role: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "u1", Issuer: "teaterku",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)

	// Token HS512 dengan secret yang benar: algoritma di luar HS256 ditolak.
	hs512, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, accessClaims{
		Role: "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "u1", Issuer: "teaterku",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString([]byte(testSecret))

	// Token tanpa masa berlaku.
	noExp, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims{
		Role:             "user",
		RegisteredClaims: jwt.RegisteredClaims{Subject: "u1", Issuer: "teaterku"},
	}).SignedString([]byte(testSecret))

	// Token tanpa subject.
	noSub, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims{
		Role: "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "teaterku", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString([]byte(testSecret))

	// Token tanpa role.
	noRole, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: "u1", Issuer: "teaterku",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString([]byte(testSecret))

	tests := []struct{ name, token string }{
		{"tanda tangan diubah satu karakter", tampered},
		{"kedaluwarsa", expired},
		{"secret lain", fromOtherSecret},
		{"penerbit lain", fromOtherIssuer},
		{"algoritma none", noneToken},
		{"algoritma HS512", hs512},
		{"tanpa masa berlaku", noExp},
		{"tanpa subject", noSub},
		{"tanpa role", noRole},
		{"sampah", "bukan.token.jwt"},
		{"kosong", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := m.ParseAccessToken(tt.token); !errors.Is(err, ErrInvalidToken) {
				t.Errorf("err = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestMasaBerlakuToken(t *testing.T) {
	m := newTestManager(t) // berlaku 15 menit
	issuedAt := time.Now()
	m.now = func() time.Time { return issuedAt }
	token, err := m.GenerateAccessToken("u1", "user")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name  string
		age   time.Duration
		valid bool
	}{
		{"umur 14 menit", 14 * time.Minute, true},
		{"umur 16 menit", 16 * time.Minute, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m.now = func() time.Time { return issuedAt.Add(tt.age) }
			_, err := m.ParseAccessToken(token)
			if tt.valid {
				if err != nil {
					t.Errorf("seharusnya masih berlaku, dapat %v", err)
				}
				return
			}
			if !errors.Is(err, ErrInvalidToken) || !errors.Is(err, jwt.ErrTokenExpired) {
				t.Errorf("ingin ErrInvalidToken dengan penyebab kedaluwarsa, dapat %v", err)
			}
		})
	}
}
