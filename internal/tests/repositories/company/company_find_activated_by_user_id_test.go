package company

import (
	"errors"
	"testing"

	"tg-mailer/internal/models"
	"tg-mailer/internal/repositories"
	"tg-mailer/pkg/pgcontainer"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestFindActivatedByUserID(t *testing.T) {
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

	expectedUser := models.User{
		ID:   1,
		Name: "test",
	}

	expectedCompany := models.Company{
		ID:          1,
		Name:        "test",
		IsActivated: true,
	}

	expectedTheSecondCompany := models.Company{
		ID:          2,
		Name:        "test 2",
		IsActivated: true,
	}

	if _, err := pool.Exec(t.Context(), `INSERT INTO users(id, name) VALUES ($1, $2)`, expectedUser.ID, expectedUser.Name); err != nil {
		t.Errorf("unexpected error while inserting data: %s", err)
	}

	if _, err := pool.Exec(t.Context(), `INSERT INTO companies(id, name, is_activated) VALUES ($1, $2, $3)`, expectedCompany.ID, expectedCompany.Name, expectedCompany.IsActivated); err != nil {
		t.Errorf("unexpected error while inserting data: %s", err)
	}

	if _, err := pool.Exec(t.Context(), `INSERT INTO companies(id, name, is_activated) VALUES ($1, $2, $3)`, expectedTheSecondCompany.ID, expectedTheSecondCompany.Name, expectedTheSecondCompany.IsActivated); err != nil {
		t.Errorf("unexpected error while inserting data: %s", err)
	}
	companyRepo := repositories.NewCompany(pool)

	t.Run("not found", func(t *testing.T) {
		_, err := companyRepo.FindActivatedByUserID(t.Context(), expectedUser.ID)
		if err == nil {
			t.Errorf("expected error %s but got nil", models.ErrCompanyNotFound)
		}

		if !errors.Is(err, models.ErrCompanyNotFound) {
			t.Errorf("expected error %s but got %s", models.ErrCompanyNotFound, err)
		}
	})

	t.Run("not found when non activated exists", func(t *testing.T) {
		if _, err := pool.Exec(t.Context(), `INSERT INTO companies(id, name, is_activated) VALUES ($1, $2, $3)`, 3, "non activated", false); err != nil {
			t.Errorf("unexpected error while inserting data: %s", err)
		}

		_, err := companyRepo.FindActivatedByUserID(t.Context(), expectedUser.ID)
		if err == nil {
			t.Errorf("expected error %s but got nil", models.ErrCompanyNotFound)
		}

		if !errors.Is(err, models.ErrCompanyNotFound) {
			t.Errorf("expected error %s but got %s", models.ErrCompanyNotFound, err)
		}
	})

	t.Run("find one company", func(t *testing.T) {
		if _, err := pool.Exec(t.Context(), `INSERT INTO users_companies(company_id, user_id) VALUES ($1, $2)`, expectedCompany.ID, expectedUser.ID); err != nil {
			t.Errorf("unexpected error while inserting data: %s", err)
		}

		companies, err := companyRepo.FindActivatedByUserID(t.Context(), expectedUser.ID)
		if err != nil {
			t.Errorf("unexpected error: %s", err)
		}

		if len(companies) != 1 {
			t.Errorf("expected companies count %d but got %d", 1, len(companies))
		}

		if companies[0] != expectedCompany {
			t.Errorf("expected company %+v but got %+v", expectedCompany, expectedTheSecondCompany)
		}
	})

	t.Run("find many companies", func(t *testing.T) {
		if _, err := pool.Exec(t.Context(), `INSERT INTO users_companies(company_id, user_id) VALUES ($1, $2)`, expectedTheSecondCompany.ID, expectedUser.ID); err != nil {
			t.Errorf("unexpected error while inserting data: %s", err)
		}

		companies, err := companyRepo.FindActivatedByUserID(t.Context(), expectedUser.ID)
		if err != nil {
			t.Errorf("unexpected error: %s", err)
		}

		if len(companies) != 2 {
			t.Errorf("expected companies count %d but got %d", 2, len(companies))
		}

		if companies[0] != expectedCompany {
			t.Errorf("expected company %+v but got %+v", expectedCompany, expectedTheSecondCompany)
		}

		if companies[1] != expectedTheSecondCompany {
			t.Errorf("expected company %+v but got %+v", expectedCompany, expectedTheSecondCompany)
		}
	})
}
