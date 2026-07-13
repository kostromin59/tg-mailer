package user_test

import (
	"errors"
	"testing"

	"tg-mailer/internal/models"
	"tg-mailer/internal/repositories"
	"tg-mailer/pkg/pgcontainer"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestFindByID(t *testing.T) {
	t.Parallel()

	if testing.Short() {
		t.Skip("it is long test")
	}

	container, connStr := pgcontainer.Run(t)
	defer func() {
		_ = container.Terminate(t.Context())
	}()

	pool, err := pgxpool.New(t.Context(), connStr)
	if err != nil {
		t.Fatal(err)
	}

	userRepo := repositories.NewUser(pool)

	t.Run("not found", func(t *testing.T) {
		_, err := userRepo.FindByID(t.Context(), 1)
		if err == nil {
			t.Errorf("expected error %s but got nil", models.ErrUserNotFound)
		}

		if !errors.Is(err, models.ErrUserNotFound) {
			t.Errorf("expected error %s but got %s", models.ErrUserNotFound, err)
		}
	})

	t.Run("find user", func(t *testing.T) {
		expectedUser := models.User{
			ID:   1,
			Name: "test",
		}

		if _, err := pool.Exec(t.Context(), `INSERT INTO users(id, name) VALUES ($1, $2)`, expectedUser.ID, expectedUser.Name); err != nil {
			t.Errorf("unexpected error while inserting data: %s", err)
		}

		user, err := userRepo.FindByID(t.Context(), 1)
		if err != nil {
			t.Errorf("unexpected error: %s", err)
		}

		if user != expectedUser {
			t.Errorf("expected user %+v but got %+v", expectedUser, user)
		}
	})
}
