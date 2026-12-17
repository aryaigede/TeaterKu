package service

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

// ReportService menerima request laporan okupansi dan pendapatan. Saat ini
// masih kerangka: setiap method menjawab 501 sampai T34b selesai.
type ReportService struct{}

// NewReportService membuat ReportService kerangka.
func NewReportService() *ReportService {
	return &ReportService{}
}

// Occupancy menangani GET /reports/occupancy?date=.
// TODO(T34b): hitung kursi terisi dari reservasi confirmed dibanding kapasitas
// studio pada jadwal di tanggal terkait menurut APP_TIMEZONE, dengan
// memanfaatkan index {status, showtime.start_time} (RANCANGAN 6.3, 7, 8).
//
// @Summary Laporan okupansi (belum tersedia)
// @Tags laporan
// @Produce json
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /reports/occupancy [get]
func (s *ReportService) Occupancy(*fiber.Ctx) error {
	return helper.NotImplemented()
}

// Revenue menangani GET /reports/revenue?from=&to=.
// TODO(T34b): jumlahkan total_price reservasi confirmed menurut tanggal tayang
// dalam rentang from-to (validasi from <= to, APP_TIMEZONE -> UTC) dengan
// memanfaatkan index {status, showtime.start_time} (RANCANGAN 6.3, 7, 8).
//
// @Summary Laporan pendapatan (belum tersedia)
// @Tags laporan
// @Produce json
// @Failure 501 {object} model.ErrorResponse "NOT_IMPLEMENTED: fitur belum tersedia"
// @Router /reports/revenue [get]
func (s *ReportService) Revenue(*fiber.Ctx) error {
	return helper.NotImplemented()
}
