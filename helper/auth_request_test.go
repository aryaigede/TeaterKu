package helper

import (
	"strings"
	"testing"

	"github.com/aryaigede/TeaterKu/app/model"
)

func TestRegisterRequest(t *testing.T) {
	tests := []struct {
		name   string
		change func(*model.RegisterRequest)
		want   map[string]string
	}{
		{"semua field benar", func(r *model.RegisterRequest) {}, nil},
		{"username 3 karakter", func(r *model.RegisterRequest) { r.Username = "abc" }, nil},
		{"username 2 karakter", func(r *model.RegisterRequest) { r.Username = "ab" }, map[string]string{"username": "minimal 3 karakter"}},
		{"username 30 karakter", func(r *model.RegisterRequest) { r.Username = strings.Repeat("a", 30) }, nil},
		{"username 31 karakter", func(r *model.RegisterRequest) { r.Username = strings.Repeat("a", 31) }, map[string]string{"username": "maksimal 30 karakter"}},
		{"username hanya spasi", func(r *model.RegisterRequest) { r.Username = "   " }, map[string]string{"username": "wajib diisi"}},
		{"email kosong", func(r *model.RegisterRequest) { r.Email = "" }, map[string]string{"email": "wajib diisi"}},
		{"email salah format", func(r *model.RegisterRequest) { r.Email = "fina-at-mail" }, map[string]string{"email": "format email tidak valid"}},
		{"password 8 karakter", func(r *model.RegisterRequest) { r.Password = "12345678" }, nil},
		{"password 7 karakter", func(r *model.RegisterRequest) { r.Password = "1234567" }, map[string]string{"password": "minimal 8 karakter"}},
		{"password 72 karakter", func(r *model.RegisterRequest) { r.Password = strings.Repeat("a", 72) }, nil},
		{"password 73 karakter", func(r *model.RegisterRequest) { r.Password = strings.Repeat("a", 73) }, map[string]string{"password": "maksimal 72 karakter"}},
		{"password kosong", func(r *model.RegisterRequest) { r.Password = "" }, map[string]string{"password": "wajib diisi"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := model.RegisterRequest{Username: "fina", Email: "fina@example.com", Password: "rahasia123"}
			tt.change(&req)
			checkFields(t, ValidateStruct(req), tt.want)
		})
	}
}

func TestLoginAndTokenRequest(t *testing.T) {
	checkFields(t, ValidateStruct(model.LoginRequest{Email: "fina@example.com", Password: "x"}), nil)
	checkFields(t, ValidateStruct(model.LoginRequest{}), map[string]string{"email": "wajib diisi", "password": "wajib diisi"})
	checkFields(t, ValidateStruct(model.RefreshTokenRequest{RefreshToken: "abc"}), nil)
	checkFields(t, ValidateStruct(model.RefreshTokenRequest{RefreshToken: " "}), map[string]string{"refresh_token": "wajib diisi"})
	checkFields(t, ValidateStruct(model.ChangeRoleRequest{Role: "admin"}), nil)
	checkFields(t, ValidateStruct(model.ChangeRoleRequest{}), map[string]string{"role": "wajib diisi"})
}
