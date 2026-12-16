package helper

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ErrInvalidToken dikembalikan untuk semua token yang ditolak: rusak, diubah,
// kedaluwarsa, salah penerbit, atau ditandatangani secret lain. Penyebab
// rincinya ikut dibungkus untuk log, tetapi tidak boleh dikirim ke client.
var ErrInvalidToken = errors.New("token tidak valid")

// accessClaims adalah isi access token. UserID disimpan di klaim standar
// "sub", dan role dibawa di token sehingga perubahan role baru berlaku setelah
// token lama habis (RANCANGAN bagian 3).
type accessClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// JWTManager membuat dan memeriksa access token.
type JWTManager struct {
	secret    []byte
	issuer    string
	accessTTL time.Duration
	now       func() time.Time // diganti di test supaya masa berlaku bisa diuji
}

// NewJWTManager membuat JWTManager. Panjang minimal secret sudah diperiksa
// config.LoadEnv, jadi di sini cukup memastikan tidak kosong.
func NewJWTManager(secret, issuer string, accessTTL time.Duration) (*JWTManager, error) {
	if secret == "" {
		return nil, errors.New("secret JWT tidak boleh kosong")
	}
	if issuer == "" {
		return nil, errors.New("issuer JWT tidak boleh kosong")
	}
	if accessTTL <= 0 {
		return nil, errors.New("masa berlaku access token harus lebih dari nol")
	}
	return &JWTManager{secret: []byte(secret), issuer: issuer, accessTTL: accessTTL, now: time.Now}, nil
}

// GenerateAccessToken membuat access token (HS256) untuk satu pengguna.
func (m *JWTManager) GenerateAccessToken(userID, role string) (string, error) {
	if userID == "" || role == "" {
		return "", errors.New("userID dan role wajib diisi")
	}

	issuedAt := m.now()
	claims := accessClaims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(issuedAt),
			ExpiresAt: jwt.NewNumericDate(issuedAt.Add(m.accessTTL)),
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("tanda tangan token: %w", err)
	}
	return signed, nil
}

// ParseAccessToken memeriksa tanda tangan, algoritma, penerbit, dan masa
// berlaku token, lalu mengembalikan identitas pengguna di dalamnya.
func (m *JWTManager) ParseAccessToken(token string) (AuthUser, error) {
	claims := &accessClaims{}
	parsed, err := jwt.ParseWithClaims(
		token,
		claims,
		func(*jwt.Token) (any, error) { return m.secret, nil },
		// Hanya HS256: token dengan algoritma lain, termasuk "none", ditolak.
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(m.now),
	)
	if err != nil {
		return AuthUser{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}
	if !parsed.Valid {
		return AuthUser{}, ErrInvalidToken
	}
	if claims.Subject == "" || claims.Role == "" {
		return AuthUser{}, fmt.Errorf("%w: sub atau role kosong", ErrInvalidToken)
	}
	return AuthUser{UserID: claims.Subject, Role: claims.Role}, nil
}
