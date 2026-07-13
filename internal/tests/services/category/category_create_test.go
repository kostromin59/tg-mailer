package category_test

import (
	"errors"
	"testing"

	"tg-mailer/internal/models"
	"tg-mailer/internal/services"

	tdl "github.com/zelenin/go-tdlib/client"
	"go.uber.org/mock/gomock"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	t.Run("success", func(t *testing.T) {
		categoryRepoMock := NewMockCategoryRepository(ctrl)
		accountPoolMock := NewMockCategoryAccountPool[*MockCategoryAccount](ctrl)
		accountMock := NewMockCategoryAccount(ctrl)

		categoryService := services.NewCategory(categoryRepoMock, accountPoolMock)

		dto := models.CreateFullCategoryDTO{
			CreateCategoryDTO: models.CreateCategoryDTO{
				Name:         "category",
				CompanyID:    1,
				Notification: false,
			},
			AccountID: "1",
			Replies:   []models.CreateReplyDTO{{Value: "1"}, {Value: "2"}},
			Channels:  []models.CreateChannelDTO{{ID: 1, URL: "1", Name: "1"}, {ID: 2, URL: "2", Name: "2"}},
			Keys:      []models.CreateKeyDTO{{Type: models.IncludeKeyType, Value: "1"}, {Type: models.ExcludeKeyType, Value: "2"}},
		}

		expectedCategory := models.Category{
			ID:           1,
			Name:         dto.Name,
			Notification: dto.Notification,
		}

		accountPoolMock.EXPECT().TakeRandom().Times(1).Return("1")
		accountPoolMock.EXPECT().TakeByID("1").Times(1).Return(accountMock, true)

		accountMock.EXPECT().ID().Times(1).Return("1")
		accountMock.EXPECT().JoinByLink("1").Times(1).Return(&tdl.Chat{Id: 1, Title: "1"}, nil)
		accountMock.EXPECT().JoinByLink("2").Times(1).Return(&tdl.Chat{Id: 2, Title: "2"}, nil)

		categoryRepoMock.EXPECT().
			CreateFull(t.Context(), dto).
			Times(1).
			Return(expectedCategory, nil)

		category, err := categoryService.Create(t.Context(), dto)
		if err != nil {
			t.Errorf("unexpected error: %s", err)
		}

		if category != expectedCategory {
			t.Errorf("expected category %+v but got %+v", expectedCategory, category)
		}
	})

	t.Run("repository create full error", func(t *testing.T) {
		categoryRepoMock := NewMockCategoryRepository(ctrl)
		accountPoolMock := NewMockCategoryAccountPool[*MockCategoryAccount](ctrl)
		accountMock := NewMockCategoryAccount(ctrl)

		categoryService := services.NewCategory(categoryRepoMock, accountPoolMock)

		dto := models.CreateFullCategoryDTO{
			CreateCategoryDTO: models.CreateCategoryDTO{
				Name:         "category",
				CompanyID:    1,
				Notification: false,
			},
			AccountID: "1",
			Replies:   []models.CreateReplyDTO{{Value: "1"}, {Value: "2"}},
			Channels:  []models.CreateChannelDTO{{ID: 1, URL: "1", Name: "1"}, {ID: 2, URL: "2", Name: "2"}},
			Keys:      []models.CreateKeyDTO{{Type: models.IncludeKeyType, Value: "1"}, {Type: models.ExcludeKeyType, Value: "2"}},
		}

		expectedErr := errors.New("expected err")

		accountPoolMock.EXPECT().TakeRandom().Times(1).Return("1")
		accountPoolMock.EXPECT().TakeByID("1").Times(1).Return(accountMock, true)

		accountMock.EXPECT().ID().Times(1).Return("1")
		accountMock.EXPECT().JoinByLink("1").Times(1).Return(&tdl.Chat{Id: 1, Title: "1"}, nil)
		accountMock.EXPECT().JoinByLink("2").Times(1).Return(&tdl.Chat{Id: 2, Title: "2"}, nil)

		categoryRepoMock.EXPECT().
			CreateFull(gomock.Any(), dto).
			Times(1).
			Return(models.Category{}, expectedErr)

		_, err := categoryService.Create(t.Context(), dto)
		if err == nil {
			t.Errorf("expected error %s but got nil", expectedErr)
		}

		if !errors.Is(err, expectedErr) {
			t.Errorf("expected error %s but got %s", expectedErr, err)
		}
	})

	t.Run("join by link error", func(t *testing.T) {
		categoryRepoMock := NewMockCategoryRepository(ctrl)
		accountPoolMock := NewMockCategoryAccountPool[*MockCategoryAccount](ctrl)
		accountMock := NewMockCategoryAccount(ctrl)

		categoryService := services.NewCategory(categoryRepoMock, accountPoolMock)

		dto := models.CreateFullCategoryDTO{
			CreateCategoryDTO: models.CreateCategoryDTO{
				Name:         "category",
				CompanyID:    1,
				Notification: false,
			},
			AccountID: "1",
			Replies:   []models.CreateReplyDTO{{Value: "1"}, {Value: "2"}},
			Channels:  []models.CreateChannelDTO{{ID: 1, URL: "1", Name: "1"}, {ID: 2, URL: "2", Name: "2"}},
			Keys:      []models.CreateKeyDTO{{Type: models.IncludeKeyType, Value: "1"}, {Type: models.ExcludeKeyType, Value: "2"}},
		}

		expectedErr := errors.New("some error")

		accountPoolMock.EXPECT().TakeRandom().Times(1).Return("1")
		accountPoolMock.EXPECT().TakeByID("1").Times(1).Return(accountMock, true)

		accountMock.EXPECT().ID().Times(1).Return("1")
		accountMock.EXPECT().JoinByLink("1").Times(1).Return(&tdl.Chat{Id: 1, Title: "1"}, nil)
		accountMock.EXPECT().JoinByLink("2").Times(1).Return(&tdl.Chat{Id: 2, Title: "2"}, expectedErr)

		_, err := categoryService.Create(t.Context(), dto)
		if err == nil {
			t.Errorf("expected error %s but got nil", expectedErr)
		}

		if !errors.Is(err, expectedErr) {
			t.Errorf("expected error %s but got %s", expectedErr, err)
		}
	})

	t.Run("account not found", func(t *testing.T) {
		categoryRepoMock := NewMockCategoryRepository(ctrl)
		accountPoolMock := NewMockCategoryAccountPool[*MockCategoryAccount](ctrl)
		categoryService := services.NewCategory(categoryRepoMock, accountPoolMock)

		dto := models.CreateFullCategoryDTO{
			CreateCategoryDTO: models.CreateCategoryDTO{
				Name:         "category",
				CompanyID:    1,
				Notification: false,
			},
			AccountID: "1",
			Replies:   []models.CreateReplyDTO{{Value: "1"}, {Value: "2"}},
			Channels:  []models.CreateChannelDTO{{ID: 1, URL: "1", Name: "1"}, {ID: 2, URL: "2", Name: "2"}},
			Keys:      []models.CreateKeyDTO{{Type: models.IncludeKeyType, Value: "1"}, {Type: models.ExcludeKeyType, Value: "2"}},
		}

		accountPoolMock.EXPECT().TakeRandom().Times(1).Return("1")
		accountPoolMock.EXPECT().TakeByID("1").Times(1).Return(nil, false)

		_, err := categoryService.Create(t.Context(), dto)
		if err == nil {
			t.Error("expected error but got nil")
		}
	})
}
