//go:build integration

package integration

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/aryaigede/TeaterKu/app/model"
	"github.com/aryaigede/TeaterKu/app/repository"
)

func newUsers(t *testing.T) repository.UserRepository {
	t.Helper()
	if err := testDB.Collection("users").Drop(context.Background()); err != nil {
		t.Fatal(err)
	}
	users := repository.NewUserRepository(testDB)
	if err := users.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	return users
}

func newTokens(t *testing.T) repository.TokenRepository {
	t.Helper()
	if err := testDB.Collection("refresh_tokens").Drop(context.Background()); err != nil {
		t.Fatal(err)
	}
	tokens := repository.NewTokenRepository(testDB)
	if err := tokens.EnsureIndexes(context.Background()); err != nil {
		t.Fatal(err)
	}
	return tokens
}

func TestUserGandaDanHurufBesarKecil(t *testing.T) {
	ctx := context.Background()
	users := newUsers(t)
	andi := model.User{Username: "Andi", Email: "Andi@x.com", PasswordHash: "hash", Role: "user", IsActive: true}
	created, err := users.Create(ctx, andi)
	if err != nil {
		t.Fatal(err)
	}

	found, err := users.FindByEmail(ctx, "ANDI@X.COM")
	if err != nil || found != created {
		t.Errorf("FindByEmail: dapat %+v, error %v", found, err)
	}

	for name, user := range map[string]model.User{
		"username sama": {Username: "andi", Email: "lain@x.com"},
		"email sama":    {Username: "lain", Email: "andi@x.com"},
	} {
		if _, err := users.Create(ctx, user); !errors.Is(err, repository.ErrDuplicate) {
			t.Errorf("%s: ingin ErrDuplicate, dapat %v", name, err)
		}
	}

	changed, err := users.UpdateRole(ctx, created.ID, "admin")
	if err != nil || changed.Role != "admin" {
		t.Errorf("UpdateRole: dapat %+v, error %v", changed, err)
	}
	if _, err := users.FindByID(ctx, "abc"); !errors.Is(err, repository.ErrInvalidID) {
		t.Errorf("FindByID id salah: dapat %v", err)
	}
	if _, err := users.FindByID(ctx, unknownID); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("FindByID tidak ada: dapat %v", err)
	}
}

func TestTokenHanyaBisaDipakaiSekali(t *testing.T) {
	ctx := context.Background()
	tokens := newTokens(t)
	now := time.Now().UTC()
	err := tokens.Create(ctx, model.RefreshToken{UserID: unknownID, TokenHash: "a", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	const attempts = 20
	errs := make([]error, attempts)
	var wg sync.WaitGroup
	for i := range attempts {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = tokens.Revoke(ctx, "a", now)
		}()
	}
	wg.Wait()

	succeeded := 0
	for _, err := range errs {
		switch {
		case err == nil:
			succeeded++
		case !errors.Is(err, repository.ErrNotFound):
			t.Errorf("error tak terduga: %v", err)
		}
	}
	if succeeded != 1 {
		t.Errorf("berhasil %d kali, ingin tepat 1", succeeded)
	}
}

func TestTokenKedaluwarsaDitolak(t *testing.T) {
	ctx := context.Background()
	tokens := newTokens(t)
	now := time.Now().UTC()
	err := tokens.Create(ctx, model.RefreshToken{UserID: unknownID, TokenHash: "b", ExpiresAt: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	// Waktu "sekarang" dimajukan, jadi tidak bergantung pada jadwal TTL.
	if _, err := tokens.Revoke(ctx, "b", now.Add(2*time.Hour)); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("ingin ErrNotFound, dapat %v", err)
	}
}
