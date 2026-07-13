package tdclient

import (
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"gopkg.in/telebot.v4"
)

type TGBotAuthorizer struct {
	chatID int64
	bot    *telebot.Bot
	codes  map[string]chan string
	mu     sync.RWMutex
}

func NewTGBotAuthorizer(bot *telebot.Bot, chatID int64) *TGBotAuthorizer {
	ta := &TGBotAuthorizer{
		bot:    bot,
		codes:  make(map[string]chan string),
		chatID: chatID,
	}

	ta.init()
	return ta
}

func (ta *TGBotAuthorizer) init() {
	ta.bot.Handle("/id", func(ctx telebot.Context) error {
		return ctx.Reply(fmt.Sprintf("Ваш ID: %d", ctx.Sender().ID))
	})

	ta.bot.Handle(telebot.OnText, func(ctx telebot.Context) error {
		slog.Info("chat id", "id", ctx.Sender().ID)
		if ctx.Sender().ID != ta.chatID {
			return nil
		}

		text := ctx.Message().Text
		text = strings.TrimSpace(text)

		parts := strings.Split(text, ":")
		if len(parts) != 2 {
			if err := ctx.Reply("Не смог разобрать сообщение"); err != nil {
				return err
			}
			return nil
		}

		ta.mu.Lock()
		defer ta.mu.Unlock()

		ch, ok := ta.codes[parts[0]]
		if !ok {
			if err := ctx.Reply("Данный аккаунт не требует авторизации"); err != nil {
				return err
			}
			return nil
		}

		ch <- parts[1]
		close(ch)
		delete(ta.codes, parts[0])

		return nil
	})
}

func (ta *TGBotAuthorizer) AskCode(id string, username string) <-chan string {
	ta.mu.Lock()
	defer ta.mu.Unlock()

	ch := make(chan string)
	ta.codes[id] = ch
	if _, err := ta.bot.Send(&telebot.Chat{ID: ta.chatID}, fmt.Sprintf("Требуется код для аккаунта <b>%s</b>. Для ввода кода отправьте сообщение вида <code>%s:код</code>", username, id)); err != nil {
		slog.Error("sending auth request error", slog.String("err", err.Error()), slog.String("username", username), slog.String("id", id))
	}

	return ch
}
