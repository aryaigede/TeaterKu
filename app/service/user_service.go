package service

import (
	"context"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
	"github.com/aryaigede/TeaterKu/helper"
)

const (
	defaultUserLimit = 10
	maxUserLimit     = 100
)

type UserStore interface {
	FindAll(ctx context.Context, filter model.UserFilter) ([]model.User, bool, error)
	UpdateRole(ctx context.Context, id, role string) (model.User, error)
}

type UserService struct {
	users UserStore
	roles AuthRoleStore
}

func NewUserService(users UserStore, roles AuthRoleStore) *UserService {
	return &UserService{users: users, roles: roles}
}

// List menangani GET /users.
//
// @Summary Daftar user
// @Description Butuh permission user:list. Diurutkan dari user terbaru.
// @Tags user
// @Produce json
// @Param before query string false "Id user terakhir di halaman sebelumnya"
// @Param limit query int false "Jumlah user per halaman" minimum(1) maximum(100) default(10)
// @Security BearerAuth
// @Success 200 {object} model.ListResponse{data=[]model.User}
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: limit bukan angka atau format before salah"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: belum login, atau token salah atau kedaluwarsa"
// @Failure 403 {object} model.ErrorResponse "FORBIDDEN: tidak punya izin"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: limit di luar 1 sampai 100"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /users [get]
func (s *UserService) List(c *fiber.Ctx) error {
	limit := defaultUserLimit
	if rawLimit := c.Query("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil {
			return helper.BadRequest("limit harus berupa angka")
		}
		if parsed < 1 || parsed > maxUserLimit {
			return helper.ValidationFailed(map[string]string{
				"limit": "harus antara 1 dan 100",
			})
		}
		limit = parsed
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), authOperationTimeout)
	defer cancel()

	users, hasMore, err := s.users.FindAll(ctx, model.UserFilter{
		Before: c.Query("before"),
		Limit:  limit,
	})
	if err != nil {
		return err
	}

	var nextBefore string
	if hasMore && len(users) > 0 {
		nextBefore = users[len(users)-1].ID
	}

	return helper.List(c, "daftar pengguna berhasil diambil", users, model.Meta{
		Limit:      limit,
		HasMore:    hasMore,
		NextBefore: nextBefore,
	})
}

// ChangeRole menangani PATCH /users/:id/role.
//
// @Summary Ubah role user
// @Description Butuh permission role:assign. Role baru berlaku setelah access token lama user itu habis.
// @Tags user
// @Accept json
// @Produce json
// @Param id path string true "Id user" example(6ad56544b40373846866ed4a)
// @Param body body model.ChangeRoleRequest true "Role baru"
// @Security BearerAuth
// @Success 200 {object} model.SuccessResponse{data=model.User}
// @Failure 400 {object} model.ErrorResponse "BAD_REQUEST: JSON rusak atau format id salah"
// @Failure 401 {object} model.ErrorResponse "UNAUTHORIZED: belum login, atau token salah atau kedaluwarsa"
// @Failure 403 {object} model.ErrorResponse "FORBIDDEN: tidak punya izin, atau mengubah role sendiri"
// @Failure 404 {object} model.ErrorResponse "NOT_FOUND: user tidak ditemukan"
// @Failure 415 {object} model.ErrorResponse "UNSUPPORTED_MEDIA_TYPE: Content-Type bukan application/json"
// @Failure 422 {object} model.ErrorResponse "VALIDATION_ERROR: role tidak dikenal"
// @Failure 500 {object} model.ErrorResponse "INTERNAL_ERROR: kesalahan server"
// @Router /users/{id}/role [patch]
func (s *UserService) ChangeRole(c *fiber.Ctx) error {
	actor, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("login diperlukan")
	}

	var req model.ChangeRoleRequest
	if err := helper.ParseBody(c, &req); err != nil {
		return err
	}
	if err := validateRoleChange(actor.UserID, c.Params("id")); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(c.UserContext(), authOperationTimeout)
	defer cancel()

	if _, err := s.roles.FindByID(ctx, req.Role); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.ValidationFailed(map[string]string{
				"role": "role tidak dikenal",
			})
		}
		return err
	}

	updated, err := s.users.UpdateRole(ctx, c.Params("id"), req.Role)
	if err != nil {
		return err
	}

	return helper.OK(c, "role pengguna berhasil diperbarui", updated)
}
