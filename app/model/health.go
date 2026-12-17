package model

// HealthResponse adalah isi data pada GET /health saat semuanya sehat.
type HealthResponse struct {
	Database string `json:"database" example:"up"`
}
