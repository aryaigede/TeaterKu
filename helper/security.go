package helper

import "golang.org/x/crypto/bcrypt"

// HashPassword mengubah password menjadi hash bcrypt yang aman disimpan.
//
// bcrypt menolak password yang lebih panjang dari 72 byte
// (bcrypt.ErrPasswordTooLong). Batas itu harus diperiksa sebelum fungsi ini
// dipanggil, dengan len(password) > 72, supaya client mendapat 422, bukan 500.
// Tag validate:"max=72" tidak cukup karena menghitung karakter, bukan byte:
// 40 huruf "é" lolos max=72, padahal ukurannya 80 byte.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword memeriksa apakah password cocok dengan hash. Hash yang rusak
// dianggap tidak cocok, jadi pemanggil cukup memakai satu hasil bool.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
