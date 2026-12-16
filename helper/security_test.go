package helper

import (
	"strings"
	"testing"
)

func TestHashDanCheckPassword(t *testing.T) {
	hash, err := HashPassword("rahasia123")
	if err != nil {
		t.Fatalf("HashPassword error = %v", err)
	}
	if hash == "rahasia123" {
		t.Fatal("hash tidak boleh sama dengan password asli")
	}

	tests := []struct {
		name     string
		hash     string
		password string
		want     bool
	}{
		{"password benar", hash, "rahasia123", true},
		{"password salah", hash, "rahasia124", false},
		{"password kosong", hash, "", false},
		{"hash rusak", "bukan-hash-bcrypt", "rahasia123", false},
		{"hash kosong", "", "rahasia123", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CheckPassword(tt.hash, tt.password); got != tt.want {
				t.Errorf("CheckPassword() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHashPasswordDibatasiByteBukanKarakter(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"72 byte", strings.Repeat("a", 72), false},
		{"73 byte", strings.Repeat("a", 73), true},
		{"36 karakter, 72 byte", strings.Repeat("é", 36), false},
		{"40 karakter, 80 byte", strings.Repeat("é", 40), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := HashPassword(tt.password); (err != nil) != tt.wantErr {
				t.Errorf("error = %v, ingin error %v", err, tt.wantErr)
			}
		})
	}
}
