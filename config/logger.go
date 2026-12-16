package config

import (
	"io"
	"log/slog"
	"os"

	"gopkg.in/natefinch/lumberjack.v2"
)

// NewLogger menulis log JSON ke terminal dan logs/app.log. File diganti otomatis
// setelah 10 MB. Closer dipanggil saat aplikasi berhenti.
func NewLogger(level slog.Level) (*slog.Logger, io.Closer) {
	file := &lumberjack.Logger{
		Filename:   "logs/app.log",
		MaxSize:    10, // MB
		MaxBackups: 5,
		MaxAge:     30, // hari
	}
	// Terminal ditulis lebih dulu: MultiWriter berhenti di penulis pertama yang
	// gagal, jadi log tetap terlihat walaupun file tidak bisa ditulis.
	output := io.MultiWriter(os.Stdout, file)
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level})), file
}
