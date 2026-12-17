package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/service"
)

// registerReport memetakan URL laporan okupansi dan pendapatan.
// TODO(T30b): pasang middleware permission report:read setelah fitur auth dan
// RBAC selesai (RANCANGAN bagian 3 dan 8).
// TODO(T34b): ganti implementasi kerangka dengan aggregation laporan pada
// RANCANGAN bagian 6.3, 7, dan 8.
func registerReport(api fiber.Router, reports *service.ReportService) {
	api.Get("/reports/occupancy", reports.Occupancy)
	api.Get("/reports/revenue", reports.Revenue)
}
