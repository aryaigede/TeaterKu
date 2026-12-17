package service

import (
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/helper"
)

func TestValidateRegistration(t *testing.T) {
	tests := []struct {
		name, username, password string
		want                     map[string]string // nil berarti harus diterima
	}{
		{"valid", "fina", "password1", nil},
		{"username tepat 3 karakter", "ani", "password1", nil},
		{"username tepat 3 karakter di antara spasi", "  ani  ", "password1", nil},
		{"username pendek ditutupi spasi", "  ab  ", "password1", map[string]string{"username": "minimal 3 karakter"}},
		{"huruf beraksen dihitung satu karakter", "éé", "password1", map[string]string{"username": "minimal 3 karakter"}},
		{"password 72 byte", "fina", strings.Repeat("a", 72), nil},
		{"password 73 byte", "fina", strings.Repeat("a", 73), map[string]string{"password": "maksimal 72 byte"}},
		{"40 huruf beraksen berukuran 80 byte", "fina", strings.Repeat("é", 40), map[string]string{"password": "maksimal 72 byte"}},
		{"keduanya dilaporkan sekaligus", " a ", strings.Repeat("a", 73), map[string]string{
			"username": "minimal 3 karakter", "password": "maksimal 72 byte",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRegistration(model.RegisterRequest{Username: tt.username, Password: tt.password})
			if tt.want == nil {
				if err != nil {
					t.Fatalf("harus diterima, dapat %v", err)
				}
				return
			}
			var appErr *helper.AppError
			if !errors.As(err, &appErr) || appErr.Status != 422 || !maps.Equal(appErr.Fields, tt.want) {
				t.Fatalf("ingin 422 %v, dapat %+v", tt.want, err)
			}
		})
	}
}

func TestNewRegistrationUser(t *testing.T) {
	got := newRegistrationUser(model.RegisterRequest{Username: " fina ", Email: "fina@x.com", Password: "rahasia1"}, "hash")
	want := model.User{Username: "fina", Email: "fina@x.com", PasswordHash: "hash", Role: "user", IsActive: true}
	if got != want {
		t.Errorf("dapat %+v, ingin %+v", got, want)
	}
}

func TestRefreshTokenAcakDanDisimpanSebagaiHash(t *testing.T) {
	first, firstHash, err := generateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	second, _, err := generateRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Error("dua token tidak boleh sama")
	}
	if first == firstHash || hashRefreshToken(first) != firstHash {
		t.Error("yang disimpan harus hash dari token yang dikirim ke client")
	}
}
