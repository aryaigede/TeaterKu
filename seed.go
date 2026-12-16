package main

import (
	"context"
	"log/slog"

	"github.com/aryaigede/TeaterKu/app/repository"
)

var initialGenres = []string{
	"Aksi", "Petualangan", "Animasi", "Komedi", "Drama",
	"Horor", "Romantis", "Fiksi Ilmiah", "Thriller", "Dokumenter",
}

// seed mengisi data awal dan aman dijalankan berulang kali.
func seed(ctx context.Context, genres repository.GenreRepository, logger *slog.Logger) error {
	created := 0
	for _, name := range initialGenres {
		isNew, err := genres.EnsureExists(ctx, name)
		if err != nil {
			return err
		}
		if isNew {
			created++
		}
	}
	logger.Info("seed genre selesai", "dibuat", created, "sudah_ada", len(initialGenres)-created)
	return nil
}
