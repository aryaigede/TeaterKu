package model

import "time"

// RegisterRequest adalah isi POST /auth/register. Role tidak ada di sini
// karena registrasi publik selalu menghasilkan role user.
//
// max=72 menghitung karakter, sedangkan bcrypt membatasi 72 byte. Pemeriksaan
// byte dilakukan service sebelum hashing (lihat catatan di helper.HashPassword).
type RegisterRequest struct {
	Username string `json:"username" validate:"notblank,min=3,max=30" binding:"required" example:"budi"`
	Email    string `json:"email" validate:"notblank,email,max=254" binding:"required" example:"budi@example.com"`
	Password string `json:"password" validate:"required,min=8,max=72" example:"rahasia123"`
}

// LoginRequest adalah isi POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email" validate:"notblank,email" binding:"required" example:"budi@example.com"`
	Password string `json:"password" validate:"required" example:"rahasia123"`
}

// RefreshTokenRequest adalah isi POST /auth/refresh dan POST /auth/logout.
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"notblank" binding:"required"`
}

// TokenPair adalah hasil login dan refresh. ExpiresIn dalam detik dan berlaku
// untuk access token.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type" example:"Bearer"`
	ExpiresIn    int    `json:"expires_in" example:"900"`
}

// Profile adalah isi GET /auth/me: data user beserta permission role-nya.
type Profile struct {
	User
	Permissions []string `json:"permissions" example:"genre:manage,movie:manage"`
}

// RefreshToken adalah catatan refresh token di database. Yang disimpan hanya
// hash-nya (TokenHash), sehingga token asli tidak bisa dibaca dari database.
// RevokedAt nil berarti token belum dicabut.
type RefreshToken struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}
