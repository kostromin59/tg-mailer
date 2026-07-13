package listeners

import (
	"context"
	"log/slog"
	"time"

	"tg-mailer/internal/api/tdclient"
	"tg-mailer/internal/events"

	"github.com/google/uuid"
	tdl "github.com/zelenin/go-tdlib/client"
)

type Tdlib struct {
	ed       events.Dispatcher
	tdClient *tdclient.Client
}

func NewTdlib(
	ed events.Dispatcher,
	tdClient *tdclient.Client,
) *Tdlib {
	return &Tdlib{
		ed:       ed,
		tdClient: tdClient,
	}
}

func (t *Tdlib) Start(ctx context.Context) {
	const op = "listeners.Tdlib.Start"
	listener := t.tdClient.Listeners()

	log := slog.With(slog.String("op", op))

	for {
		select {
		case <-ctx.Done():
			return
		case upd, ok := <-listener.Updates:
			if !ok {
				return
			}

			if upd.GetClass() != tdl.ClassUpdate {
				continue
			}

			switch updateByType := upd.(type) {
			case *tdl.UpdateNewMessage:
				switch content := updateByType.Message.Content.(type) {
				case *tdl.MessageText:
					eventID, err := uuid.NewRandom()
					if err != nil {
						log.Error("unable to create eventID", slog.String("err", err.Error()))
						continue
					}

					messageTime := time.Unix(int64(updateByType.Message.Date), 0)
					if updateByType.Message.Date == 0 {
						messageTime = time.Now()
					}

					chat, err := t.tdClient.GetChatByID(updateByType.Message.ChatId)
					if err != nil {
						log.Error("unable to get chat by id", slog.String("err", err.Error()))
						continue
					}

					e := &events.NewMessageDTO{
						EventID:     eventID.String(),
						Content:     content.Text.Text,
						MessageID:   updateByType.Message.Id,
						ChannelID:   updateByType.Message.ChatId,
						ChannelName: chat.Title,
						AccountID:   t.tdClient.ID(),
						MessageTime: messageTime.Add(3 * time.Hour),
						ThreadID:    updateByType.Message.MessageThreadId,
					}

					link, err := t.tdClient.GetMessageLink(updateByType.Message.ChatId, updateByType.Message.Id)
					if err != nil {
						log.Error("unable to get message link", slog.String("err", err.Error()))
					} else {
						e.Link = link
					}

					// if updateByType.Message.IsChannelPost {
					// 	e.Link = fmt.Sprintf("https://t.me/c/%d/%d", updateByType.Message.ChatId, updateByType.Message.Id)
					// }

					slog.Info("new message", slog.Any("e", e))
					t.ed.Dispatch(e)
				}
			}
		}
	}
}
