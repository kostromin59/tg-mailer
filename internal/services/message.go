package services

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"tg-mailer/internal/events"
	"tg-mailer/internal/models"

	"github.com/google/uuid"
)

type MessageCategoryRepository interface {
	FindWithKeysByChannelIDAndAccountID(context.Context, models.ChannelID, models.AccountID) ([]models.CategoryWithKeysAndChannelCategoryID, error)
}

type Message struct {
	ed           events.Dispatcher
	categoryRepo MessageCategoryRepository
}

func NewMessage(
	ed events.Dispatcher,
	categoryRepo MessageCategoryRepository,
) *Message {
	return &Message{
		ed:           ed,
		categoryRepo: categoryRepo,
	}
}

func (m *Message) Handle(ctx context.Context, e events.Event) {
	const op = "services.Message.Handle"
	log := slog.With(
		slog.String("op", op),
		slog.String("e", e.Event()),
	)

	switch dto := e.(type) {
	case *events.NewMessageDTO:
		log := log.With(
			slog.Int64("channelID", dto.ChannelID),
			slog.String("accountID", dto.AccountID),
		)

		categories, err := m.categoryRepo.FindWithKeysByChannelIDAndAccountID(ctx, models.ChannelID(dto.ChannelID), models.AccountID(dto.AccountID))
		if err != nil {
			if errors.Is(err, models.ErrCategoryNotFound) {
				// log.Warn("categories by channel id not found")
				return
			}

			log.Error("find categories with keys by channel id error", slog.String("err", err.Error()))
			return
		}

		for _, c := range categories {
			for _, k := range c.Keys {
				if k.Type != models.ExcludeKeyType {
					continue
				}

				if strings.Contains(strings.ToLower(dto.Content), strings.ToLower(k.Value)) {
					return
				}
			}

			for _, k := range c.Keys {
				if k.Type != models.IncludeKeyType {
					continue
				}

				if strings.Contains(strings.ToLower(dto.Content), strings.ToLower(k.Value)) {
					eventID, err := uuid.NewRandom()
					if err != nil {
						log.Error("unable to create eventID")
					} else {
						m.ed.Dispatch(&events.NotifyDTO{
							EventID:            eventID.String(),
							MessageID:          dto.MessageID,
							MessageChannelID:   dto.ChannelID,
							MessageTime:        dto.MessageTime,
							MessageContent:     dto.Content,
							ChannelCategoryID:  c.ChannelCategoryID,
							MessageChannelName: dto.ChannelName,
							CategoryID:         int64(c.Category.ID),
							CategoryName:       c.Category.Name,
							MessageLink:        dto.Link,
							Notification:       c.Notification,
							AccountID:          dto.AccountID,
							ThreadID:           dto.ThreadID,
						})
					}

					break
				}
			}
		}
	}
}
