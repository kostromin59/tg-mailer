package services

import (
	"context"
	"fmt"

	"tg-mailer/internal/models"

	tdl "github.com/zelenin/go-tdlib/client"
)

//go:generate go tool mockgen -destination ../tests/services/category/mock_category_repository_test.go -package category_test . CategoryRepository
type CategoryRepository interface {
	CreateFull(ctx context.Context, dto models.CreateFullCategoryDTO) (models.Category, error)
}

//go:generate go tool mockgen -destination ../tests/services/category/mock_account_test.go -package category_test . CategoryAccount
type CategoryAccount interface {
	ID() string
	JoinByLink(string) (*tdl.Chat, error)
}

//go:generate go tool mockgen -destination ../tests/services/category/mock_account_pool_test.go -package category_test . CategoryAccountPool
type CategoryAccountPool[Account CategoryAccount] interface {
	TakeByID(id string) (Account, bool)
	TakeRandom() string
}

type Category[Account CategoryAccount] struct {
	categoryRepo CategoryRepository
	accountPool  CategoryAccountPool[Account]
}

func NewCategory[Account CategoryAccount](
	categoryRepo CategoryRepository,
	accountPool CategoryAccountPool[Account],
) *Category[Account] {
	return &Category[Account]{
		accountPool:  accountPool,
		categoryRepo: categoryRepo,
	}
}

func (c *Category[Account]) Create(ctx context.Context, dto models.CreateFullCategoryDTO) (models.Category, error) {
	const op = "services.Category.Create"

	random := c.accountPool.TakeRandom()
	randomAccount, ok := c.accountPool.TakeByID(random)
	if !ok {
		return models.Category{}, fmt.Errorf("account not found")
	}

	dto.AccountID = models.AccountID(randomAccount.ID())

	for i, v := range dto.Channels {
		chat, err := randomAccount.JoinByLink(v.URL)
		if err != nil {
			return models.Category{}, fmt.Errorf("%s: %w", op, err)
		}

		dto.Channels[i].ID = chat.Id
		dto.Channels[i].Name = chat.Title

		if chat.Permissions.CanSendBasicMessages {
			dto.Notification = true
		}
	}

	category, err := c.categoryRepo.CreateFull(ctx, dto)
	if err != nil {
		return models.Category{}, fmt.Errorf("%s: %w", op, err)
	}

	return category, nil
}
