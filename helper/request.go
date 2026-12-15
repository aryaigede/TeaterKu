package helper

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime"

	"github.com/gofiber/fiber/v2"
)

// ParseBody membaca JSON ke dst (pointer ke struct) lalu memvalidasinya.
//
// BodyParser milik Fiber tidak dipakai karena ikut menerima data form dan
// menjawab 422 untuk Content-Type yang tidak dikenal, padahal seharusnya 415.
func ParseBody(c *fiber.Ctx, dst any) error {
	body := c.Body()
	if len(bytes.TrimSpace(body)) == 0 {
		return BadRequest("isi request tidak boleh kosong")
	}

	mediaType, _, err := mime.ParseMediaType(c.Get(fiber.HeaderContentType))
	if err != nil || mediaType != fiber.MIMEApplicationJSON {
		return UnsupportedMediaType("Content-Type harus application/json")
	}

	if err := json.Unmarshal(body, dst); err != nil {
		return decodeError(err)
	}
	return ValidateStruct(dst)
}

// decodeError membedakan kesalahan client dari kesalahan pemanggilan ParseBody.
func decodeError(err error) error {
	var invalidTarget *json.InvalidUnmarshalError
	if errors.As(err, &invalidTarget) {
		return fmt.Errorf("dekode isi request: %w", err)
	}

	result := BadRequest("isi request tidak valid, periksa format JSON")
	var wrongType *json.UnmarshalTypeError
	if errors.As(err, &wrongType) && wrongType.Field != "" {
		result.Message = fmt.Sprintf("tipe data field %s tidak sesuai", wrongType.Field)
	}
	result.Err = err
	return result
}
