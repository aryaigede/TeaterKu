// Package model berisi entitas serta bentuk request dan response.
// Package ini tidak mengimpor package proyek maupun driver MongoDB.
package model

// SuccessResponse adalah bentuk respons sukses untuk satu data.
type SuccessResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// ListResponse adalah bentuk respons sukses untuk daftar berhalaman.
type ListResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	Meta    Meta   `json:"meta"`
}

// Meta berisi keterangan cursor pagination. NextBefore dikirim kembali oleh
// client sebagai parameter before untuk mengambil halaman berikutnya.
type Meta struct {
	Limit      int    `json:"limit" example:"10"`
	HasMore    bool   `json:"has_more" example:"false"`
	NextBefore string `json:"next_before,omitempty"`
}

// ErrorResponse adalah bentuk semua respons gagal. Fields hanya terisi untuk
// VALIDATION_ERROR.
type ErrorResponse struct {
	Success   bool              `json:"success" example:"false"`
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}
