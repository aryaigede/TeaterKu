package helper

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
)

// requestIDKey adalah kunci bawaan middleware requestid milik Fiber.
const requestIDKey = "requestid"

// OK menjawab 200 dengan satu data.
func OK(c *fiber.Ctx, message string, data any) error {
	return c.Status(fiber.StatusOK).JSON(model.SuccessResponse{Success: true, Message: message, Data: data})
}

// Created menjawab 201. location adalah alamat data yang baru dibuat.
func Created(c *fiber.Ctx, location, message string, data any) error {
	c.Location(location)
	return c.Status(fiber.StatusCreated).JSON(model.SuccessResponse{Success: true, Message: message, Data: data})
}

// List menjawab 200 dengan daftar berhalaman. Slice nil diganti slice kosong
// supaya client selalu menerima [], bukan null.
func List[T any](c *fiber.Ctx, message string, data []T, meta model.Meta) error {
	if data == nil {
		data = []T{}
	}
	return c.Status(fiber.StatusOK).JSON(model.ListResponse{Success: true, Message: message, Data: data, Meta: meta})
}

// NoContent menjawab 204 tanpa isi.
func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// Fail menulis respons gagal. Hanya dipanggil oleh newErrorResponder; service
// cukup mengembalikan error. appErr.Err sengaja tidak ikut dikirim.
func Fail(c *fiber.Ctx, appErr *AppError) error {
	return c.Status(appErr.Status).JSON(model.ErrorResponse{
		Code:      appErr.Code,
		Message:   appErr.Message,
		Fields:    appErr.Fields,
		RequestID: RequestID(c),
	})
}

// RequestID mengembalikan id request, atau teks kosong bila request ditolak
// sebelum middleware berjalan.
func RequestID(c *fiber.Ctx) string {
	id, _ := c.Locals(requestIDKey).(string)
	return id
}
