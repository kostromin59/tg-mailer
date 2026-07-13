package tgbot

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"tg-mailer/internal/events"
	"tg-mailer/internal/models"

	"gopkg.in/telebot.v4"
)

type NotifyUserRepository interface {
	FindByCategoryID(context.Context, models.CategoryID) ([]models.User, error)
}

type Notify struct {
	bot      *telebot.Bot
	userRepo NotifyUserRepository
}

func NewNotify(
	bot *telebot.Bot,
	userRepo NotifyUserRepository,
) *Notify {
	return &Notify{
		bot:      bot,
		userRepo: userRepo,
	}
}

func (n *Notify) Handle(ctx context.Context, e events.Event) {
	const op = "tgbot.Notify.Handle"
	log := slog.With(
		slog.String("op", op),
		slog.String("e", e.Event()),
	)

	switch dto := e.(type) {
	case *events.NotifyDTO:
		if !dto.Notification {
			return
		}

		// TODO: Save into handled messages
		// Возможно надо добавить тип обработки для сохранения
		users, err := n.userRepo.FindByCategoryID(ctx, models.CategoryID(dto.CategoryID))
		if err != nil {
			if errors.Is(err, models.ErrUserNotFound) {
				// log.Warn("users by category id not found")
				return
			}

			log.Error("find users by category id error", slog.String("err", err.Error()))
			return
		}

		msg := fmt.Sprintf("Категория: %s\n\n", dto.CategoryName)
		msg += fmt.Sprintf("Чат: %s\n", dto.MessageChannelName)
		if dto.MessageLink != "" {
			msg += fmt.Sprintf("Ссылка на сообщение: %s\n", dto.MessageLink)
		}
		msg += fmt.Sprintf("Время сообщения: %s\n\n", dto.MessageTime.Format("02.01.2006 15:04:05"))
		msg += fmt.Sprintf("<blockquote>%s</blockquote>", dto.MessageContent)

		for _, u := range users {
			if _, err := n.bot.Send(&telebot.User{
				ID: int64(u.ID),
			}, msg); err != nil {
				log.Error("send notify error", slog.Int64("userID", int64(u.ID)), slog.String("err", err.Error()))
			}
		}
	}
}
