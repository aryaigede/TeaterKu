package helper

import (
	"encoding/json"
	"testing"

	"github.com/aryaigede/TeaterKu/app/model"
)

func TestReservationRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"1 kursi", `{"showtime_id":"x","seats":["A1"]}`, nil},
		{"6 kursi", `{"showtime_id":"x","seats":["A1","A2","A3","A4","A5","A6"]}`, nil},
		{"7 kursi", `{"showtime_id":"x","seats":["A1","A2","A3","A4","A5","A6","A7"]}`, map[string]string{"seats": "maksimal 6 item"}},
		{"tanpa kursi", `{"showtime_id":"x","seats":[]}`, map[string]string{"seats": "minimal 1 item"}},
		{"kursi sama dua kali", `{"showtime_id":"x","seats":["A5","A5"]}`, map[string]string{"seats": "tidak boleh berisi nilai yang sama"}},
		{"label kosong", `{"showtime_id":"x","seats":["A1",""]}`, map[string]string{"seats[1]": "wajib diisi"}},
		{"semua kosong", `{}`, map[string]string{"showtime_id": "wajib diisi", "seats": "wajib diisi"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req model.ReservationRequest
			if err := json.Unmarshal([]byte(tt.body), &req); err != nil {
				t.Fatal(err)
			}
			checkFields(t, ValidateStruct(&req), tt.want)
		})
	}
}

func TestPatchReservationRequest(t *testing.T) {
	checkFields(t, ValidateStruct(model.PatchReservationRequest{Status: "cancelled"}), nil)
	checkFields(t, ValidateStruct(model.PatchReservationRequest{Status: "confirmed"}), map[string]string{"status": "harus salah satu dari: cancelled"})
	checkFields(t, ValidateStruct(model.PatchReservationRequest{}), map[string]string{"status": "wajib diisi"})
}
