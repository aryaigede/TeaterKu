package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/helper"
)

const (
	defaultRoleName   = "user"
	minUsernameLength = 3
	maxPasswordBytes  = 72
	refreshTokenLen   = 32
)

func newRegistrationUser(req model.RegisterRequest, passwordHash string) model.User {
	return model.User{
		Username:     strings.TrimSpace(req.Username),
		Email:        strings.TrimSpace(req.Email),
		PasswordHash: passwordHash,
		Role:         defaultRoleName,
		IsActive:     true,
	}
}

// validateRegistration memeriksa aturan yang tidak bisa dijaga tag validate:
// panjang username dihitung setelah spasi di tepinya dibuang, karena yang
// disimpan adalah hasil itu, dan password dibatasi dalam byte oleh bcrypt.
func validateRegistration(req model.RegisterRequest) error {
	fields := make(map[string]string)
	if utf8.RuneCountInString(strings.TrimSpace(req.Username)) < minUsernameLength {
		fields["username"] = fmt.Sprintf("minimal %d karakter", minUsernameLength)
	}
	if len(req.Password) > maxPasswordBytes {
		fields["password"] = fmt.Sprintf("maksimal %d byte", maxPasswordBytes)
	}
	if len(fields) > 0 {
		return helper.ValidationFailed(fields)
	}
	return nil
}

func generateRefreshToken() (raw string, hash string, err error) {
	buf := make([]byte, refreshTokenLen)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = hex.EncodeToString(buf)
	return raw, hashRefreshToken(raw), nil
}

func hashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func newRefreshTokenRecord(userID, tokenHash string, now, expiresAt time.Time) model.RefreshToken {
	return model.RefreshToken{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}
}
