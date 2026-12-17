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
