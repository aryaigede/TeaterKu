package service

import (
	"errors"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/aryaigede/TeaterKu/helper"
)

func TestValidateRoleChange(t *testing.T) {
	const actor = "6ad56544b40373846866ed4a"
	tests := []struct {
		name, target string
		allowed      bool
	}{
		{"orang lain", "6ad56544b40373846866ed4b", true},
		{"diri sendiri", actor, false},
		{"diri sendiri dengan huruf besar", "6AD56544B40373846866ED4A", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRoleChange(actor, tt.target)
			if tt.allowed {
				if err != nil {
					t.Fatalf("harus diterima, dapat %v", err)
				}
				return
			}
			var appErr *helper.AppError
			if !errors.As(err, &appErr) || appErr.Status != fiber.StatusForbidden {
				t.Fatalf("ingin status 403, dapat %v", err)
			}
		})
	}
}
