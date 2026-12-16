package helper

import "golang.org/x/crypto/bcrypt"

// HashPassword mengubah password menjadi hash bcrypt yang aman disimpan.
//
// bcrypt hanya membaca 72 byte pertama dan menolak password yang lebih panjang
// (bcrypt.ErrPasswordTooLong). Batas itu harus sudah dijaga validasi request,
// misalnya validate:"min=8,max=72", supaya client mendapat 422, bukan 500.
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
