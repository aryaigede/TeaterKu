// Package helper berisi fungsi bantu untuk request, response, error, dan validasi.
package helper

import (
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/repository"
)

// Kode error yang dikirim ke client (RANCANGAN bagian 8).
const (
	CodeBadRequest           = "BAD_REQUEST"
	CodeUnauthorized         = "UNAUTHORIZED"
	CodeForbidden            = "FORBIDDEN"
	CodeNotFound             = "NOT_FOUND"
	CodeMethodNotAllowed     = "METHOD_NOT_ALLOWED"
	CodeConflict             = "CONFLICT"
	CodeGenreInUse           = "GENRE_IN_USE"
	CodePayloadTooLarge      = "PAYLOAD_TOO_LARGE"
	CodeUnsupportedMediaType = "UNSUPPORTED_MEDIA_TYPE"
	CodeValidation           = "VALIDATION_ERROR"
	CodeTooManyRequests      = "TOO_MANY_REQUESTS"
	CodeInternal             = "INTERNAL_ERROR"
	CodeNotImplemented       = "NOT_IMPLEMENTED"
	CodeServiceUnavailable   = "SERVICE_UNAVAILABLE"
)

// AppError adalah error yang sudah diketahui status dan kodenya.
// Message dan Fields aman dikirim ke client, sedangkan Err hanya untuk log.
type AppError struct {
	Status  int
	Code    string
	Message string
	Fields  map[string]string
	Err     error
}

// Error dipakai untuk log, jadi isinya boleh memuat detail teknis.
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return e.Code + ": " + e.Message
}

// Unwrap membuat errors.Is dan errors.As bisa menelusuri penyebab aslinya.
func (e *AppError) Unwrap() error { return e.Err }

func BadRequest(message string) *AppError {
	return &AppError{Status: fiber.StatusBadRequest, Code: CodeBadRequest, Message: message}
}

func Unauthorized(message string) *AppError {
	return &AppError{Status: fiber.StatusUnauthorized, Code: CodeUnauthorized, Message: message}
}

func Forbidden(message string) *AppError {
	return &AppError{Status: fiber.StatusForbidden, Code: CodeForbidden, Message: message}
}

func NotFound(message string) *AppError {
	return &AppError{Status: fiber.StatusNotFound, Code: CodeNotFound, Message: message}
}

// Conflict menerima kode karena status 409 punya beberapa kode berbeda,
// misalnya CONFLICT dan SEAT_TAKEN.
func Conflict(code, message string) *AppError {
	return &AppError{Status: fiber.StatusConflict, Code: code, Message: message}
}

func UnsupportedMediaType(message string) *AppError {
	return &AppError{Status: fiber.StatusUnsupportedMediaType, Code: CodeUnsupportedMediaType, Message: message}
}

// ValidationFailed menerima pesan per field, misalnya {"title": "wajib diisi"}.
func ValidationFailed(fields map[string]string) *AppError {
	return &AppError{
		Status:  fiber.StatusUnprocessableEntity,
		Code:    CodeValidation,
		Message: "validasi gagal",
		Fields:  fields,
	}
}

func TooManyRequests(message string) *AppError {
	return &AppError{Status: fiber.StatusTooManyRequests, Code: CodeTooManyRequests, Message: message}
}

// NotImplemented dipakai endpoint yang masih berupa kerangka.
func NotImplemented() *AppError {
	return &AppError{Status: fiber.StatusNotImplemented, Code: CodeNotImplemented, Message: "fitur belum tersedia"}
}

func ServiceUnavailable(message string, err error) *AppError {
	return &AppError{Status: fiber.StatusServiceUnavailable, Code: CodeServiceUnavailable, Message: message, Err: err}
}

// Internal menyimpan penyebab asli untuk log dan memberi client pesan umum.
func Internal(err error) *AppError {
	return &AppError{
		Status:  fiber.StatusInternalServerError,
		Code:    CodeInternal,
		Message: "terjadi kesalahan pada server",
		Err:     err,
	}
}

// ToAppError menerjemahkan error apa pun menjadi AppError. Error yang tidak
// dikenali selalu menjadi 500, sehingga detailnya tidak bocor ke client.
func ToAppError(err error) *AppError {
	// AppError diperiksa lebih dulu supaya pesan khusus dari service, misalnya
	// "film tidak ditemukan", tidak tertimpa pesan umum di bawah.
	var appErr *AppError
	if errors.As(err, &appErr) && appErr != nil {
		return appErr
	}

	var known *AppError
	var fiberErr *fiber.Error
	switch {
	case errors.Is(err, repository.ErrInvalidID):
		known = BadRequest("format id tidak valid")
	case errors.Is(err, repository.ErrNotFound):
		known = NotFound("data tidak ditemukan")
	case errors.Is(err, repository.ErrDuplicate):
		known = Conflict(CodeConflict, "data sudah ada")
	case errors.As(err, &fiberErr) && fiberErr != nil:
		known = fromFiberError(fiberErr)
	default:
		return Internal(err)
	}
	known.Err = err
	return known
}

// fromFiberError menangani error yang dibuat Fiber sendiri, misalnya URL tidak
// dikenal. Pesan aslinya tidak dipakai karena bisa memuat detail teknis.
func fromFiberError(err *fiber.Error) *AppError {
	switch err.Code {
	case fiber.StatusUnauthorized:
		return Unauthorized("autentikasi diperlukan")
	case fiber.StatusForbidden:
		return Forbidden("akses ditolak")
	case fiber.StatusNotFound:
		return NotFound("endpoint tidak ditemukan")
	case fiber.StatusMethodNotAllowed:
		return &AppError{Status: err.Code, Code: CodeMethodNotAllowed, Message: "method tidak didukung untuk endpoint ini"}
	case fiber.StatusRequestEntityTooLarge:
		return &AppError{Status: err.Code, Code: CodePayloadTooLarge, Message: "isi request terlalu besar"}
	case fiber.StatusUnsupportedMediaType:
		return UnsupportedMediaType("Content-Type harus application/json")
	case fiber.StatusTooManyRequests:
		return TooManyRequests("terlalu banyak permintaan, coba lagi nanti")
	case fiber.StatusNotImplemented:
		return NotImplemented()
	case fiber.StatusServiceUnavailable:
		return ServiceUnavailable("layanan sedang tidak tersedia", nil)
	}
	if err.Code >= 400 && err.Code < 500 {
		return BadRequest("permintaan tidak valid")
	}
	return Internal(err)
}
