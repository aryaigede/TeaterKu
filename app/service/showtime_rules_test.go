package service

import (
	"errors"
	"testing"
	"time"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/helper"
)

// wib adalah zona waktu tetap UTC+7, supaya test tidak bergantung pada data zona
// waktu di komputer yang menjalankannya.
var wib = time.FixedZone("WIB", 7*60*60)

// testNow dipakai semua test sebagai "waktu sekarang": 20 Desember 2026 pukul
// 10:00 WIB. Sengaja tepat di kelipatan 15 menit, supaya kasus "tepat sekarang"
// hanya bisa ditolak oleh aturan masa depan, bukan oleh aturan kelipatan.
var testNow = time.Date(2026, 12, 20, 10, 0, 0, 0, wib)

func wantStatus(t *testing.T, err error, status int) {
	t.Helper()
	var appErr *helper.AppError
	if !errors.As(err, &appErr) || appErr.Status != status {
		t.Fatalf("dapat error %v, ingin status %d", err, status)
	}
}

func TestValidateStartTime(t *testing.T) {
	tests := []struct {
		name       string
		start      time.Time
		wantStatus int // 0 berarti harus diterima
	}{
		{"kelipatan 15 menit berikutnya", time.Date(2026, 12, 20, 10, 15, 0, 0, wib), 0},
		{"tepat di jam", time.Date(2026, 12, 20, 19, 0, 0, 0, wib), 0},
		{"zona waktu lain tetap kelipatan", time.Date(2026, 12, 20, 12, 45, 0, 0, time.UTC), 0},
		{"tepat sekarang ditolak", testNow, 422},
		{"15 menit yang lalu", time.Date(2026, 12, 20, 9, 45, 0, 0, wib), 422},
		{"menit bukan kelipatan 15", time.Date(2026, 12, 20, 19, 7, 0, 0, wib), 422},
		{"ada detik", time.Date(2026, 12, 20, 19, 0, 1, 0, wib), 422},
		{"ada milidetik", time.Date(2026, 12, 20, 19, 0, 0, int(time.Millisecond), wib), 422},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateStartTime(tt.start, testNow)
			if tt.wantStatus == 0 {
				if err != nil {
					t.Fatalf("dapat error %v, ingin diterima", err)
				}
				return
			}
			wantStatus(t, err, tt.wantStatus)
		})
	}
}

func TestComputeEndTime(t *testing.T) {
	start := time.Date(2026, 12, 20, 19, 0, 0, 0, wib)
	tests := []struct {
		name     string
		duration int
		wantEnd  time.Time
	}{
		// 120 + 15 = 135 menit, sudah kelipatan 15.
		{"film 120 menit", 120, time.Date(2026, 12, 20, 21, 15, 0, 0, wib)},
		// 1 + 15 = 16 menit, dibulatkan ke atas menjadi 30.
		{"durasi minimum 1 menit", 1, time.Date(2026, 12, 20, 19, 30, 0, 0, wib)},
		// 15 + 15 = 30 menit, tidak perlu dibulatkan.
		{"tepat kelipatan", 15, time.Date(2026, 12, 20, 19, 30, 0, 0, wib)},
		// 16 + 15 = 31 menit, dibulatkan menjadi 45.
		{"lewat satu menit dari kelipatan", 16, time.Date(2026, 12, 20, 19, 45, 0, 0, wib)},
		// 600 + 15 = 615 menit = 10 jam 15 menit.
		{"durasi maksimum 600 menit", 600, time.Date(2026, 12, 21, 5, 15, 0, 0, wib)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := computeEndTime(start, tt.duration); !got.Equal(tt.wantEnd) {
				t.Fatalf("dapat %v, ingin %v", got, tt.wantEnd)
			}
		})
	}
}

func TestBuildTimeSlots(t *testing.T) {
	start := time.Date(2026, 12, 20, 19, 0, 0, 0, wib)
	tests := []struct {
		name      string
		duration  int
		wantCount int
	}{
		{"film 120 menit menjadi 9 potongan", 120, 9},
		{"durasi 1 menit menjadi 2 potongan", 1, 2},
		{"durasi 16 menit menjadi 3 potongan", 16, 3},
		{"durasi 600 menit menjadi 41 potongan", 600, 41},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			end := computeEndTime(start, tt.duration)
			slots := buildTimeSlots(start, end)
			if len(slots) != tt.wantCount {
				t.Fatalf("dapat %d potongan, ingin %d", len(slots), tt.wantCount)
			}
			if !slots[0].Equal(start) {
				t.Errorf("potongan pertama %v, ingin sama dengan mulai %v", slots[0], start)
			}
			if last := slots[len(slots)-1]; !last.Add(slotLength).Equal(end) {
				t.Errorf("potongan terakhir %v, ingin 15 menit sebelum selesai %v", last, end)
			}
			for i := 1; i < len(slots); i++ {
				if gap := slots[i].Sub(slots[i-1]); gap != slotLength {
					t.Fatalf("jarak potongan ke-%d adalah %v, ingin 15 menit", i, gap)
				}
			}
		})
	}
}

// TestTimeSlotsOverlap memastikan dua jadwal yang bertumpuk berbagi minimal satu
// potongan (sehingga ditolak index unik), sedangkan jadwal yang bersambung tidak.
func TestTimeSlotsOverlap(t *testing.T) {
	first := time.Date(2026, 12, 20, 19, 0, 0, 0, wib)
	firstSlots := buildTimeSlots(first, computeEndTime(first, 120)) // 19:00–21:15

	tests := []struct {
		name        string
		start       time.Time
		wantOverlap bool
	}{
		{"mulai di tengah jadwal pertama", time.Date(2026, 12, 20, 20, 0, 0, 0, wib), true},
		{"mulai 15 menit sebelum jadwal pertama selesai", time.Date(2026, 12, 20, 21, 0, 0, 0, wib), true},
		{"mulai tepat saat jadwal pertama selesai", time.Date(2026, 12, 20, 21, 15, 0, 0, wib), false},
		{"selesai tepat saat jadwal pertama mulai", time.Date(2026, 12, 20, 16, 45, 0, 0, wib), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			second := buildTimeSlots(tt.start, computeEndTime(tt.start, 120))
			if got := sharesSlot(firstSlots, second); got != tt.wantOverlap {
				t.Fatalf("berbagi potongan = %v, ingin %v", got, tt.wantOverlap)
			}
		})
	}
}

func sharesSlot(a, b []time.Time) bool {
	seen := make(map[time.Time]bool, len(a))
	for _, slot := range a {
		seen[slot.UTC()] = true
	}
	for _, slot := range b {
		if seen[slot.UTC()] {
			return true
		}
	}
	return false
}

func TestNewShowtime(t *testing.T) {
	movie := model.Movie{ID: "m1", Title: "Laskar Pelangi", DurationMinutes: 120}
	studio := model.Studio{ID: "s1", Name: "Studio 1", Rows: 8, SeatsPerRow: 12}

	t.Run("jadwal valid", func(t *testing.T) {
		req := model.ShowtimeRequest{
			MovieID: "m1", StudioID: "s1", Price: 45000,
			StartTime: time.Date(2026, 12, 20, 19, 0, 0, 0, wib),
		}
		got, err := newShowtime(req, movie, studio, testNow)
		if err != nil {
			t.Fatalf("dapat error %v", err)
		}
		if got.StartTime.Location() != time.UTC {
			t.Errorf("start_time harus UTC, dapat zona %v", got.StartTime.Location())
		}
		if want := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC); !got.StartTime.Equal(want) {
			t.Errorf("start_time %v, ingin %v", got.StartTime, want)
		}
		if want := time.Date(2026, 12, 20, 14, 15, 0, 0, time.UTC); !got.EndTime.Equal(want) {
			t.Errorf("end_time %v, ingin %v", got.EndTime, want)
		}
		if len(got.TimeSlots) != 9 {
			t.Errorf("time_slots berisi %d, ingin 9", len(got.TimeSlots))
		}
		if got.Status != model.ShowtimeScheduled || got.Version != 1 || got.Price != 45000 {
			t.Errorf("status, version, atau harga salah: %+v", got)
		}
		if got.Movie.Title != "Laskar Pelangi" || got.Studio.Rows != 8 || got.Studio.SeatsPerRow != 12 {
			t.Errorf("salinan film atau studio salah: %+v %+v", got.Movie, got.Studio)
		}
	})

	t.Run("start_time tidak kelipatan 15 ditolak", func(t *testing.T) {
		req := model.ShowtimeRequest{Price: 45000, StartTime: time.Date(2026, 12, 20, 19, 10, 0, 0, wib)}
		_, err := newShowtime(req, movie, studio, testNow)
		wantStatus(t, err, 422)
	})
}

func TestDayRange(t *testing.T) {
	tests := []struct {
		name       string
		raw        string
		wantFrom   time.Time
		wantStatus int // 0 berarti harus diterima
	}{
		// Tengah malam WIB sama dengan pukul 17:00 UTC hari sebelumnya.
		{"tanggal valid", "2026-12-20", time.Date(2026, 12, 19, 17, 0, 0, 0, time.UTC), 0},
		{"kosong berarti hari ini", "", time.Date(2026, 12, 19, 17, 0, 0, 0, time.UTC), 0},
		{"pergantian tahun", "2027-01-01", time.Date(2026, 12, 31, 17, 0, 0, 0, time.UTC), 0},
		{"urutan terbalik", "20-12-2026", time.Time{}, 400},
		{"tanggal tidak ada", "2026-02-30", time.Time{}, 400},
		{"bukan tanggal", "besok", time.Time{}, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to, err := dayRange(tt.raw, testNow, wib)
			if tt.wantStatus != 0 {
				wantStatus(t, err, tt.wantStatus)
				return
			}
			if err != nil {
				t.Fatalf("dapat error %v", err)
			}
			if !from.Equal(tt.wantFrom) {
				t.Errorf("from %v, ingin %v", from, tt.wantFrom)
			}
			if to.Sub(from) != 24*time.Hour {
				t.Errorf("rentang %v, ingin 24 jam", to.Sub(from))
			}
			if from.Location() != time.UTC || to.Location() != time.UTC {
				t.Errorf("from dan to harus UTC")
			}
		})
	}
}
