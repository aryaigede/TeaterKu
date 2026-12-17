package service

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/aryaigede/TeaterKu/helper"
)

const maxGenreNameLength = 100

// normalizeGenreName merapikan spasi di awal dan akhir nama genre lalu
// memastikan panjangnya memenuhi batas (1 sampai 100 karakter).
func normalizeGenreName(raw string) (string, error) {
	name := strings.TrimSpace(raw)
	if name == "" {
		return "", helper.ValidationFailed(map[string]string{
			"name": "wajib diisi",
		})
	}
	if utf8.RuneCountInString(name) > maxGenreNameLength {
		return "", helper.ValidationFailed(map[string]string{
			"name": fmt.Sprintf("maksimal %d karakter", maxGenreNameLength),
		})
	}
	return name, nil
}

// genreLocation menyusun header Location untuk genre yang baru dibuat.
func genreLocation(basePath, id string) string {
	return strings.TrimRight(basePath, "/") + "/" + id
}
