package helper

import "testing"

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

func TestHashPasswordMenolakPasswordTerlaluPanjang(t *testing.T) {
	panjang := make([]byte, 73) // bcrypt hanya menerima sampai 72 byte
	for i := range panjang {
		panjang[i] = 'a'
	}
	if _, err := HashPassword(string(panjang)); err == nil {
		t.Fatal("password 73 byte seharusnya ditolak")
	}
}
