package tgbot

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tg-mailer/internal/models"

	"gopkg.in/telebot.v4"
)

type CompanyRepository interface {
	FindActivatedByUserID(context.Context, models.UserID) ([]models.Company, error)
}

type Companies struct {
	companyRepo CompanyRepository
}

func NewCompanies(companyRepo CompanyRepository) *Companies {
	return &Companies{
		companyRepo: companyRepo,
	}
}

func (u *Companies) ValidateMiddleware() telebot.MiddlewareFunc {
	const op = "tgbot.CompaniesMiddleware.Validate"

	return func(next telebot.HandlerFunc) telebot.HandlerFunc {
		return func(ctx telebot.Context) error {
			c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()

			companies, err := u.companyRepo.FindActivatedByUserID(c, models.UserID(ctx.Sender().ID))
			if err != nil {
				if errors.Is(err, models.ErrCompanyNotFound) {
					if err := ctx.Reply("Доступ запрещен. Обратитесь к менеджеру https://t.me/parsingmaster_manager"); err != nil {
						return fmt.Errorf("%s: %w", op, err)
					}

					return nil
				}

				return fmt.Errorf("%s: %w", op, err)
			}

			if len(companies) == 1 {
				ctx.Set(ContextCompanyKey, companies[0])
				return next(ctx)
			}

			// TODO: many companies
			if err := ctx.Reply("Функционал нескольких компаний на текущий момент не поддерживается."); err != nil {
				return fmt.Errorf("%s: %w", op, err)
			}

			return nil
		}
	}
}
