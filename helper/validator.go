package helper

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
)

// validate dipakai bersama karena validator menyimpan cache struktur dan aman
// dipanggil dari banyak goroutine.
var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())

	// Nama field mengikuti tag json supaya client melihat "duration_minutes",
	// bukan "DurationMinutes".
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})

	// notblank menolak teks yang hanya berisi spasi, yang oleh required dianggap
	// sudah terisi.
	if err := v.RegisterValidation("notblank", validators.NotBlank); err != nil {
		panic(err) // hanya terjadi bila nama tag salah, jadi ketahuan saat menyala
	}
	// optional_url menerima teks kosong supaya PATCH bisa menghapus URL.
	v.RegisterAlias("optional_url", "len=0|http_url")
	return v
}

// ValidateStruct memeriksa tag validate pada struct. Pelanggaran aturan menjadi
// 422 dengan satu pesan untuk setiap field.
func ValidateStruct(data any) error {
	err := validate.Struct(data)
	if err == nil {
		return nil
	}

	var violations validator.ValidationErrors
	if !errors.As(err, &violations) {
		// data bukan struct: kesalahan di kode kita, bukan kesalahan client.
		return fmt.Errorf("validasi struct: %w", err)
	}

	fields := make(map[string]string, len(violations))
	for _, violation := range violations {
		fields[fieldName(violation)] = violationMessage(violation)
	}
	return ValidationFailed(fields)
}

// fieldName membuang nama struct di depan: "CreateRequest.seats[0]" menjadi
// "seats[0]".
func fieldName(violation validator.FieldError) string {
	if _, name, found := strings.Cut(violation.Namespace(), "."); found {
		return name
	}
	return violation.Field()
}

// violationMessage tidak pernah mengembalikan teks kosong, termasuk untuk tag
// yang belum punya pesan khusus.
func violationMessage(violation validator.FieldError) string {
	param := violation.Param()
	switch violation.Tag() {
	case "required", "notblank":
		return "wajib diisi"
	case "min", "gte":
		return "minimal " + param + unit(violation.Kind())
	case "max", "lte":
		return "maksimal " + param + unit(violation.Kind())
	case "len":
		return "harus tepat " + param + unit(violation.Kind())
	case "gt":
		return "harus lebih dari " + param + unit(violation.Kind())
	case "lt":
		return "harus kurang dari " + param + unit(violation.Kind())
	case "oneof":
		return "harus salah satu dari: " + strings.Join(strings.Fields(param), ", ")
	case "email":
		return "format email tidak valid"
	case "url", "http_url", "optional_url":
		return "format URL tidak valid"
	case "unique":
		return "tidak boleh berisi nilai yang sama"
	default:
		return "tidak valid"
	}
}

// unit membedakan arti angka batas: panjang teks, jumlah item, atau nilai.
func unit(kind reflect.Kind) string {
	switch kind {
	case reflect.String:
		return " karakter"
	case reflect.Slice, reflect.Array, reflect.Map:
		return " item"
	default:
		return ""
	}
}
