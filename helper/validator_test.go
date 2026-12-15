package helper

import (
	"errors"
	"maps"
	"strings"
	"testing"
)

type sampleRequest struct {
	Title    string   `json:"title" validate:"required,max=5"`
	Duration int      `json:"duration_minutes" validate:"min=1,max=600"`
	Poster   string   `json:"poster_url" validate:"omitempty,http_url"`
	Seats    []string `json:"seats" validate:"max=2,unique,dive,required"`
	Code     string   `json:"code" validate:"omitempty,alphanum"`
}

func TestValidateStruct(t *testing.T) {
	tests := []struct {
		name string
		data sampleRequest
		want map[string]string
	}{
		{"batas bawah valid", sampleRequest{Title: "a", Duration: 1}, nil},
		{"batas atas valid", sampleRequest{Title: "abcde", Duration: 600}, nil},
		{"panjang dihitung per karakter, bukan byte", sampleRequest{Title: "ééééé", Duration: 1}, nil},
		{"judul kosong", sampleRequest{Duration: 1}, map[string]string{"title": "wajib diisi"}},
		{"judul terlalu panjang", sampleRequest{Title: "abcdef", Duration: 1}, map[string]string{"title": "maksimal 5 karakter"}},
		{"durasi nol", sampleRequest{Title: "a"}, map[string]string{"duration_minutes": "minimal 1"}},
		{"durasi berlebih", sampleRequest{Title: "a", Duration: 601}, map[string]string{"duration_minutes": "maksimal 600"}},
		{"URL salah", sampleRequest{Title: "a", Duration: 1, Poster: "poster.jpg"}, map[string]string{"poster_url": "format URL tidak valid"}},
		{"item terlalu banyak", sampleRequest{Title: "a", Duration: 1, Seats: []string{"A1", "A2", "A3"}}, map[string]string{"seats": "maksimal 2 item"}},
		{"item ganda", sampleRequest{Title: "a", Duration: 1, Seats: []string{"A1", "A1"}}, map[string]string{"seats": "tidak boleh berisi nilai yang sama"}},
		{"item kosong", sampleRequest{Title: "a", Duration: 1, Seats: []string{""}}, map[string]string{"seats[0]": "wajib diisi"}},
		{"tag tanpa pesan khusus", sampleRequest{Title: "a", Duration: 1, Code: "!"}, map[string]string{"code": "tidak valid"}},
		{"beberapa field sekaligus", sampleRequest{}, map[string]string{"title": "wajib diisi", "duration_minutes": "minimal 1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStruct(&tt.data)
			if tt.want == nil {
				if err != nil {
					t.Fatalf("seharusnya valid, dapat %v", err)
				}
				return
			}

			var appErr *AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("ingin AppError, dapat %v", err)
			}
			if appErr.Status != 422 || !maps.Equal(appErr.Fields, tt.want) {
				t.Errorf("dapat %d %v, ingin 422 %v", appErr.Status, appErr.Fields, tt.want)
			}
		})
	}
}

func TestValidateStructBukanStruct(t *testing.T) {
	if got := ToAppError(ValidateStruct("teks")); got.Status != 500 || strings.Contains(got.Message, "validasi") {
		t.Errorf("kesalahan kode kita harus menjadi 500 tanpa detail, dapat %d %q", got.Status, got.Message)
	}
}
