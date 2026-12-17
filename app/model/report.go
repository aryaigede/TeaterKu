package model

import "time"

// OccupancyReport adalah respons GET /reports/occupancy untuk satu tanggal
// menurut APP_TIMEZONE.
type OccupancyReport struct {
	Date  string          `json:"date"`
	Items []OccupancyItem `json:"items"`
}

// OccupancyItem merangkum tingkat keterisian kursi satu jadwal tayang.
// StartTime disimpan dan dikirim dalam UTC.
type OccupancyItem struct {
	ShowtimeID    string    `json:"showtime_id"`
	MovieTitle    string    `json:"movie_title"`
	StudioName    string    `json:"studio_name"`
	StartTime     time.Time `json:"start_time"`
	Capacity      int       `json:"capacity"`
	BookedSeats   int       `json:"booked_seats"`
	OccupancyRate float64   `json:"occupancy_rate"`
}

// RevenueReport adalah respons GET /reports/revenue untuk rentang tanggal
// tayang from-to. TotalRevenue dalam rupiah bilangan bulat.
type RevenueReport struct {
	From          string         `json:"from"`
	To            string         `json:"to"`
	TotalRevenue  int            `json:"total_revenue"`
	TotalBookings int            `json:"total_bookings"`
	Daily         []DailyRevenue `json:"daily"`
}

// DailyRevenue merangkum pendapatan dan jumlah reservasi confirmed per hari.
type DailyRevenue struct {
	Date          string `json:"date"`
	TotalRevenue  int    `json:"total_revenue"`
	TotalBookings int    `json:"total_bookings"`
}
