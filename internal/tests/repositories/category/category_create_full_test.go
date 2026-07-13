package category_test

import (
	"testing"

	"tg-mailer/internal/models"
	"tg-mailer/internal/repositories"
	"tg-mailer/pkg/pgcontainer"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCreateFull(t *testing.T) {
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

	if _, err := pool.Exec(t.Context(), `INSERT INTO companies (name) VALUES ('test')`); err != nil {
		t.Fatal(err)
	}

	var accountID string
	row := pool.QueryRow(t.Context(), `INSERT INTO accounts (username, phone, tg_api_hash, tg_api_id, is_user_account) VALUES ('test', '+79999999999', '123', 123, false) RETURNING id`)
	if err := row.Scan(&accountID); err != nil {
		t.Fatal(err)
	}

	categoryRepo := repositories.NewCategory(pool)

	t.Run("successeful", func(t *testing.T) {
		dto := models.CreateFullCategoryDTO{
			CreateCategoryDTO: models.CreateCategoryDTO{
				Name:         "category",
				CompanyID:    1,
				Notification: false,
			},
			AccountID: models.AccountID(accountID),
			Replies:   []models.CreateReplyDTO{{Value: "1"}, {Value: "2"}},
			Channels:  []models.CreateChannelDTO{{ID: 1, URL: "1", Name: "1"}, {ID: 2, URL: "2", Name: "2"}},
			Keys:      []models.CreateKeyDTO{{Type: models.IncludeKeyType, Value: "1"}, {Type: models.ExcludeKeyType, Value: "2"}},
		}

		expectedCategory := models.Category{
			ID:           1,
			Name:         dto.Name,
			Notification: dto.Notification,
		}

		category, err := categoryRepo.CreateFull(t.Context(), dto)
		if err != nil {
			t.Fatal(err)
		}

		if category != expectedCategory {
			t.Errorf("expected category %+v but got %+v", expectedCategory, category)
		}
	})

	t.Run("the same channels", func(t *testing.T) {
		dto := models.CreateFullCategoryDTO{
			CreateCategoryDTO: models.CreateCategoryDTO{
				Name:         "new category",
				CompanyID:    1,
				Notification: true,
			},
			AccountID: models.AccountID(accountID),
			Replies:   []models.CreateReplyDTO{{Value: "1"}, {Value: "2"}},
			Channels:  []models.CreateChannelDTO{{ID: 1, URL: "1", Name: "1"}, {ID: 2, URL: "2", Name: "2"}},
			Keys:      []models.CreateKeyDTO{{Type: models.IncludeKeyType, Value: "1"}, {Type: models.ExcludeKeyType, Value: "2"}},
		}

		expectedCategory := models.Category{
			ID:           2,
			Name:         dto.Name,
			Notification: dto.Notification,
		}

		category, err := categoryRepo.CreateFull(t.Context(), dto)
		if err != nil {
			t.Fatal(err)
		}

		if category != expectedCategory {
			t.Errorf("expected category %+v but got %+v", expectedCategory, category)
		}
	})
}
