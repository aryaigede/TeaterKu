package service

import (
	"time"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/helper"
)

const (
	// slotLength adalah satuan waktu jadwal: start_time harus kelipatannya dan
	// time_slots dipecah dengan ukuran ini (RANCANGAN 7.2).
	slotLength = 15 * time.Minute
	// cleanupTime adalah jeda bersih-bersih studio setelah film selesai (aturan 3).
	cleanupTime = 15 * time.Minute
	// dateLayout adalah format parameter ?date=, contoh 2026-12-20.
	dateLayout = "2006-01-02"
)

// validateStartTime memeriksa aturan 3: start_time harus di masa depan dan jatuh
// tepat di kelipatan 15 menit, tanpa detik. now dikirim dari luar supaya fungsi
// ini bisa diuji tanpa bergantung pada jam komputer.
func validateStartTime(start, now time.Time) error {
	if !start.After(now) {
		return helper.ValidationFailed(map[string]string{
			"start_time": "harus di masa depan",
		})
	}
	// Truncate dihitung dari waktu absolut, jadi hasilnya sama di zona waktu mana pun.
	if !start.Truncate(slotLength).Equal(start) {
		return helper.ValidationFailed(map[string]string{
			"start_time": "harus tepat di kelipatan 15 menit, misalnya 19:00, 19:15, 19:30",
		})
	}
	return nil
}

// computeEndTime menghitung end_time menurut aturan 3: mulai + durasi film +
// 15 menit bersih-bersih, lalu dibulatkan ke atas ke kelipatan 15 menit.
// Contoh: film 120 menit yang mulai 19:00 selesai 21:15.
func computeEndTime(start time.Time, durationMinutes int) time.Time {
	busy := time.Duration(durationMinutes)*time.Minute + cleanupTime
	slots := (busy + slotLength - 1) / slotLength // pembagian yang dibulatkan ke atas
	return start.Add(slots * slotLength)
}

// buildTimeSlots memecah waktu tayang menjadi potongan 15 menit, dari start sampai
// sebelum end. Potongan ini disimpan di time_slots dan dijaga index unik, sehingga
// dua jadwal di studio yang sama yang berbagi satu potongan saja akan ditolak
// database (RANCANGAN 7.2). Film 120 menit menghasilkan 9 potongan.
func buildTimeSlots(start, end time.Time) []time.Time {
	var slots []time.Time
	for slot := start; slot.Before(end); slot = slot.Add(slotLength) {
		slots = append(slots, slot)
	}
	return slots
}

// newShowtime menyusun jadwal baru dari request. Film dan studio berasal dari
// database, bukan dari client, supaya judul, durasi, dan ukuran denahnya pasti
// benar. Waktu disimpan dalam UTC dan dibulatkan ke milidetik (RANCANGAN 6.1).
func newShowtime(req model.ShowtimeRequest, movie model.Movie, studio model.Studio, now time.Time) (model.Showtime, error) {
	if err := validateStartTime(req.StartTime, now); err != nil {
		return model.Showtime{}, err
	}
	// Setelah lolos validasi, start pasti tanpa detik. Truncate tetap ditulis
	// supaya aturan umum "UTC dan milidetik" terlihat jelas di sini.
	start := req.StartTime.UTC().Truncate(time.Millisecond)
	end := computeEndTime(start, movie.DurationMinutes)

	return model.Showtime{
		Movie: model.ShowtimeMovie{
			ID:              movie.ID,
			Title:           movie.Title,
			DurationMinutes: movie.DurationMinutes,
		},
		Studio: model.ShowtimeStudio{
			ID:          studio.ID,
			Name:        studio.Name,
			Rows:        studio.Rows,
			SeatsPerRow: studio.SeatsPerRow,
		},
		StartTime: start,
		EndTime:   end,
		TimeSlots: buildTimeSlots(start, end),
		Price:     req.Price,
		Status:    model.ShowtimeScheduled,
		Version:   1,
	}, nil
}

// dayRange mengubah parameter ?date= menjadi rentang waktu UTC [from, to) untuk
// satu hari penuh menurut zona waktu aplikasi (APP_TIMEZONE). Tanggal kosong
// berarti hari ini. Format yang salah dijawab 400, sama seperti limit yang bukan
// angka pada daftar film.
func dayRange(raw string, now time.Time, location *time.Location) (from, to time.Time, err error) {
	var day time.Time
	if raw == "" {
		local := now.In(location)
		day = time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
	} else {
		day, err = time.ParseInLocation(dateLayout, raw, location)
		if err != nil {
			return time.Time{}, time.Time{}, helper.BadRequest("format date harus YYYY-MM-DD, contoh 2026-12-20")
		}
	}
	// AddDate, bukan tambah 24 jam, supaya tetap benar di zona waktu yang
	// memakai pergantian jam musim panas.
	return day.UTC(), day.AddDate(0, 0, 1).UTC(), nil
}
