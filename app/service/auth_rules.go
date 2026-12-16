package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/helper"
)

const (
	defaultRoleName  = "user"
	maxPasswordBytes = 72
	refreshTokenLen  = 32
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

func validatePasswordBytes(password string) error {
	if len(password) > maxPasswordBytes {
		return helper.ValidationFailed(map[string]string{
			"password": "maksimal 72 byte",
		})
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
