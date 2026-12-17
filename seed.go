package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/config"
	"github.com/aryaigede/TeaterKu/helper"
)

const (
	adminRole = "admin"
	userRole  = "user"
)

var initialGenres = []string{
	"Aksi", "Petualangan", "Animasi", "Komedi", "Drama",
	"Horor", "Romantis", "Fiksi Ilmiah", "Thriller", "Dokumenter",
}

// initialRoles mengikuti RANCANGAN bagian 3. Role user sengaja tanpa
// permission: haknya berasal dari kepemilikan data.
var initialRoles = []model.Role{
	{ID: adminRole, Description: "Pengelola bioskop", Permissions: []string{
		helper.PermGenreManage, helper.PermMovieManage, helper.PermStudioManage,
		helper.PermShowtimeManage, helper.PermReservationReadAny, helper.PermReportRead,
		helper.PermUserList, helper.PermRoleAssign,
	}},
	{ID: userRole, Description: "Penonton", Permissions: []string{}},
}

// seedStores berisi repository yang dibutuhkan seeder.
type seedStores struct {
	genres repository.GenreRepository
	roles  repository.RoleRepository
	users  repository.UserRepository
}

// seed mengisi data awal dan aman dijalankan berulang kali.
func seed(ctx context.Context, stores seedStores, admin config.SeedAdmin, logger *slog.Logger) error {
	for _, role := range initialRoles {
		isNew, err := stores.roles.EnsureExists(ctx, role)
		if err != nil {
			return err
		}
		logger.Info("seed role", "role", role.ID, "baru", isNew)
	}

	created := 0
	for _, name := range initialGenres {
		isNew, err := stores.genres.EnsureExists(ctx, name)
		if err != nil {
			return err
		}
		if isNew {
			created++
		}
	}
	logger.Info("seed genre selesai", "dibuat", created, "sudah_ada", len(initialGenres)-created)

	return seedAdmin(ctx, stores.users, admin, logger)
}

// seedAdmin membuat admin pertama. Akun yang sudah ada tidak diubah, jadi
// menjalankan seed lagi tidak mengganti password maupun role siapa pun.
func seedAdmin(ctx context.Context, users repository.UserRepository, admin config.SeedAdmin, logger *slog.Logger) error {
	if admin.Email == "" && admin.Password == "" {
		logger.Warn("admin tidak dibuat: SEED_ADMIN_EMAIL dan SEED_ADMIN_PASSWORD kosong")
		return nil
	}

	// Aturannya sama dengan registrasi, ditambah batas 72 byte milik bcrypt.
	request := model.RegisterRequest{Username: admin.Username, Email: admin.Email, Password: admin.Password}
	if err := helper.ValidateStruct(request); err != nil {
		var appErr *helper.AppError
		if errors.As(err, &appErr) {
			// Hanya nama field dan pesannya, bukan nilainya.
			return fmt.Errorf("SEED_ADMIN_* tidak valid: %v", appErr.Fields)
		}
		return err
	}
	if len(admin.Password) > 72 {
		return errors.New("SEED_ADMIN_PASSWORD maksimal 72 byte")
	}

	hash, err := helper.HashPassword(admin.Password)
	if err != nil {
		return fmt.Errorf("hash password admin: %w", err)
	}
	_, err = users.Create(ctx, model.User{
		Username: admin.Username, Email: admin.Email, PasswordHash: hash,
		Role: adminRole, IsActive: true,
	})
	if errors.Is(err, repository.ErrDuplicate) {
		existing, findErr := users.FindByEmail(ctx, admin.Email)
		if findErr == nil && existing.Role == adminRole {
			logger.Info("admin sudah ada")
			return nil
		}
		return errors.New("admin tidak dibuat: username atau email SEED_ADMIN_* sudah dipakai akun lain")
	}
	if err != nil {
		return err
	}
	logger.Info("admin dibuat")
	return nil
}
