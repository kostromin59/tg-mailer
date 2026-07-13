package tgbot

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"

	"tg-mailer/internal/models"

	"gopkg.in/telebot.v4"
)

type CategoryStep string

var (
	CategoryStepAwaitingName         CategoryStep = "awaitingName"
	CategoryStepAwaitingKeys         CategoryStep = "awaitingKeys"
	CategoryStepAwaitingExcludeKeys  CategoryStep = "awaitingExcludeKeys"
	CategoryStepAwaitingActions      CategoryStep = "awaitingActions"
	CategoryStepAwaitingReplyMessage CategoryStep = "awaitingReply_message"
	CategoryStepAwaitingChannels     CategoryStep = "awaitingChannels"
	CategoryStepAwaitingFinishNotify CategoryStep = "awaitingFinishNotify"
)

type CategoryEditStep string

var (
	CategoryEditStepEditingName         CategoryEditStep = "editingName"
	CategoryEditStepEditingChannels     CategoryEditStep = "editingChannels"
	CategoryEditStepEditingKeys         CategoryEditStep = "editingKeys"
	CategoryEditStepEditingExcludeKeys  CategoryEditStep = "editingExcludeKeys"
	CategoryEditStepEditingReplyMessage CategoryEditStep = "editingReplyMessage"
)

type CategoryCreationState struct {
	Step        CategoryStep     `json:"step"`
	EditStep    CategoryEditStep `json:"edit_step"`
	Name        string           `json:"name"`
	Channels    []string         `json:"channels"`
	Keys        []string         `json:"keys"`
	ExcludeKeys []string         `json:"exclude_keys"`
	CompanyID   int64            `json:"company_id"`
	Replies     []string         `json:"replies"`
	NotifyBot   bool             `json:"notify_bot"`
}

type CategoryService interface {
	Create(context.Context, models.CreateFullCategoryDTO) (models.Category, error)
}

type Categories struct {
	bot             *telebot.Bot
	session         Session
	categoryService CategoryService
}

func NewCategories(bot *telebot.Bot, session Session, categoryService CategoryService) *Categories {
	return &Categories{
		bot:             bot,
		session:         session,
		categoryService: categoryService,
	}
}

func (c *Categories) Create() telebot.HandlerFunc {
	c.init()

	return func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		data, err := c.session.Get(context.Background(), fmt.Sprintf("category_creation_%d", userID))
		if err == nil && len(data) > 0 {
			var state CategoryCreationState
			if err := json.Unmarshal(data, &state); err == nil && state.Name != "" {
				return ctx.Reply("Для создания новой категории необходимо завершить предыдущую")
			}
		}

		companyRaw := ctx.Get(ContextCompanyKey)
		company, ok := companyRaw.(ContextCompanyType)
		if !ok {
			return fmt.Errorf("company not found")
		}

		state := CategoryCreationState{
			Step:      CategoryStepAwaitingName,
			CompanyID: int64(company.ID),
		}

		if err := c.saveState(userID, state); err != nil {
			return err
		}

		return ctx.Reply("Введите название категории:")
	}
}
func (c *Categories) deleteMessageWithButtons(ctx telebot.Context) error {
	if ctx.Callback() != nil && ctx.Callback().Message != nil {
		return ctx.Delete()
	}
	return nil
}

func (c *Categories) removeButtonsFromMessage(ctx telebot.Context, message string) error {
	if ctx.Callback() != nil && ctx.Callback().Message != nil {
		return ctx.Edit(message)
	}
	return nil
}

func (c *Categories) init() {
	c.bot.Handle("\fskip", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		if state.Step != CategoryStepAwaitingExcludeKeys {
			return ctx.Respond(&telebot.CallbackResponse{Text: "Неверный шаг"})
		}

		if ctx.Callback() != nil && ctx.Callback().Message != nil {
			c.bot.EditReplyMarkup(ctx.Callback().Message, &telebot.ReplyMarkup{})
		}

		return c.handleExcludeKeys(ctx, userID, "пропустить", state)
	})

	c.bot.Handle("\fadd_message", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		state.Step = CategoryStepAwaitingReplyMessage
		if err := c.saveState(userID, state); err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		ctx.Respond(&telebot.CallbackResponse{Text: "Введите сообщение"})
		return ctx.Send("Введите сообщение, которое бот будет отправлять при совпадении:")
	})

	c.bot.Handle("\fsetup_notify", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		state.NotifyBot = true
		state.Step = CategoryStepAwaitingFinishNotify
		if err := c.saveState(userID, state); err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		ctx.Respond(&telebot.CallbackResponse{Text: "Уведомления включены"})

		return c.showFinalSetup(ctx, state)
	})

	c.bot.Handle("\ffinish_setup", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		return c.showFinalSetup(ctx, state)
	})

	c.bot.Handle("\fstart_parsing", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID
		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		successText := fmt.Sprintf("✅ Категория \"%s\" создана и парсинг запущен!\n\nДанные категории:\n\n", state.Name)

		successText += "Список каналов и чатов:\n"
		for i, channel := range state.Channels {
			successText += fmt.Sprintf("%d. %s\n", i+1, channel)
		}

		successText += "\nКлючевые слова:\n"
		for i, key := range state.Keys {
			successText += fmt.Sprintf("%d. %s\n", i+1, key)
		}

		successText += "\nМинус-слова:\n"
		if len(state.ExcludeKeys) > 0 {
			for i, key := range state.ExcludeKeys {
				successText += fmt.Sprintf("%d. %s\n", i+1, key)
			}
		} else {
			successText += "Не указаны\n"
		}

		successText += "\nСообщения для рассылки:\n"
		if len(state.Replies) > 0 {
			for i, reply := range state.Replies {
				successText += fmt.Sprintf("%d. %s\n", i+1, reply)
			}
		} else {
			successText += "Не указаны\n"
		}

		successText += fmt.Sprintf("\nУведомления в боте: %s\n", map[bool]string{true: "Включены", false: "Выключены"}[state.NotifyBot])

		if err := c.removeButtonsFromMessage(ctx, successText); err != nil {
			if err := c.deleteMessageWithButtons(ctx); err != nil {
				slog.Warn("cannot delete message", slog.String("err", err.Error()))
			}
			ctx.Send("✅ Категория создана и парсинг запущен!")
		}

		if err := c.createFullCategory(state); err != nil {
			return ctx.Send("Ошибка создания категории: " + err.Error())
		}

		c.clearState(userID)
		return nil
	})

	c.bot.Handle("\fedit_name", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		state.EditStep = CategoryEditStepEditingName
		if err := c.saveState(userID, state); err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		ctx.Respond(&telebot.CallbackResponse{Text: "Редактирование названия"})
		return ctx.Send(fmt.Sprintf("Текущее название: \"%s\"\nВведите новое название:", state.Name))
	})

	c.bot.Handle("\fedit_channels", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		state.EditStep = CategoryEditStepEditingChannels
		if err := c.saveState(userID, state); err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		channelsText := "Текущие каналы:\n"
		if len(state.Channels) == 0 {
			channelsText += "Пока нет добавленных каналов\n"
		} else {
			for i, channel := range state.Channels {
				channelsText += fmt.Sprintf("%d. %s\n", i+1, channel)
			}
		}
		channelsText += "\nВведите ссылки на новые чаты или каналы для добавления (через запятую):"

		ctx.Respond(&telebot.CallbackResponse{Text: "Добавление каналов"})
		return ctx.Send(channelsText)
	})

	c.bot.Handle("\fedit_keys", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		state.EditStep = CategoryEditStepEditingKeys
		if err := c.saveState(userID, state); err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		keysText := "Текущие ключевые слова:\n"
		for i, key := range state.Keys {
			keysText += fmt.Sprintf("%d. %s\n", i+1, key)
		}
		keysText += "\nВведите новые ключевые слова (через запятую):"

		ctx.Respond(&telebot.CallbackResponse{Text: "Редактирование ключевых слов"})
		return ctx.Send(keysText)
	})

	c.bot.Handle("\fedit_exclude", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		state.EditStep = CategoryEditStepEditingExcludeKeys
		if err := c.saveState(userID, state); err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		excludeText := "Текущие минус-слова:\n"
		if len(state.ExcludeKeys) > 0 {
			for i, key := range state.ExcludeKeys {
				excludeText += fmt.Sprintf("%d. %s\n", i+1, key)
			}
		} else {
			excludeText += "Не указаны\n"
		}
		excludeText += "\nВведите новые минус-слова (через запятую) или 'пропустить':"

		replyMarkup := &telebot.ReplyMarkup{}
		skipBtn := replyMarkup.Data("Пропустить", "skip_edit")
		replyMarkup.Inline(replyMarkup.Row(skipBtn))

		if err := ctx.Respond(&telebot.CallbackResponse{Text: "Редактирование минус-слов"}); err != nil {
			return err
		}
		return ctx.Send(excludeText, replyMarkup)
	})

	c.bot.Handle("\fedit_replies", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		repliesText := "Текущие сообщения для рассылки:\n"
		if len(state.Replies) > 0 {
			for i, reply := range state.Replies {
				repliesText += fmt.Sprintf("%d. %s\n", i+1, reply)
			}
		} else {
			repliesText += "Не указаны\n"
		}

		replyMarkup := &telebot.ReplyMarkup{}
		addBtn := replyMarkup.Data("Добавить сообщение", "add_message_edit")
		clearBtn := replyMarkup.Data("Очистить все", "clear_replies")
		backBtn := replyMarkup.Data("Назад", "back_to_preview")
		replyMarkup.Inline(
			replyMarkup.Row(addBtn),
			replyMarkup.Row(clearBtn),
			replyMarkup.Row(backBtn),
		)

		if err := ctx.Respond(&telebot.CallbackResponse{Text: "Редактирование сообщений"}); err != nil {
			return err
		}
		return ctx.Send(repliesText+"\nВыберите действие:", replyMarkup)
	})

	c.bot.Handle("\fskip_edit", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		state.ExcludeKeys = []string{}
		state.EditStep = ""
		if err := c.saveState(userID, state); err != nil {
			return ctx.Respond(&telebot.CallbackResponse{Text: "Ошибка сохранения"})
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		if err := ctx.Respond(&telebot.CallbackResponse{Text: "Минус-слова очищены"}); err != nil {
			return err
		}
		return c.showFinalSetup(ctx, state)
	})

	c.bot.Handle("\fadd_message_edit", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		state.EditStep = CategoryEditStepEditingReplyMessage
		if err := c.saveState(userID, state); err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		if err := ctx.Respond(&telebot.CallbackResponse{Text: "Добавление сообщения"}); err != nil {
			return err
		}
		return ctx.Send("Введите сообщение для рассылки:")
	})

	c.bot.Handle("\fclear_replies", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		state.Replies = []string{}
		state.EditStep = ""
		if err := c.saveState(userID, state); err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		if err := ctx.Respond(&telebot.CallbackResponse{Text: "Все сообщения очищены"}); err != nil {
			return err
		}
		return c.showFinalSetup(ctx, state)
	})

	c.bot.Handle("\fback_to_preview", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		state.EditStep = ""
		if err := c.saveState(userID, state); err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		if err := ctx.Respond(&telebot.CallbackResponse{Text: "Возврат к просмотру"}); err != nil {
			return err
		}
		return c.showFinalSetup(ctx, state)
	})

	c.bot.Handle("\fdelete_category", func(ctx telebot.Context) error {

		replyMarkup := &telebot.ReplyMarkup{}
		confirmBtn := replyMarkup.Data("Да, удалить", "confirm_delete")
		cancelBtn := replyMarkup.Data("Нет, отменить", "cancel_delete")
		replyMarkup.Inline(replyMarkup.Row(confirmBtn, cancelBtn))

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}
		return ctx.Send("Вы уверены, что хотите отменить создание категории? Все введенные данные будут удалены.", replyMarkup)
	})

	c.bot.Handle("\fconfirm_delete", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		if err := c.clearState(userID); err != nil {
			slog.Warn("failed to clear category state", slog.String("err", err.Error()))
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		if err := ctx.Respond(&telebot.CallbackResponse{Text: "Создание категории отменено"}); err != nil {
			return err
		}
		return ctx.Send("Создание категории отменено. Все данные очищены.")
	})

	c.bot.Handle("\fcancel_delete", func(ctx telebot.Context) error {
		userID := ctx.Sender().ID

		state, err := c.getState(userID)
		if err != nil {
			return err
		}

		if err := c.deleteMessageWithButtons(ctx); err != nil {
			slog.Warn("cannot delete message", slog.String("err", err.Error()))
		}

		return c.showFinalSetup(ctx, state)
	})
}

func (c *Categories) HandleCategoryCreation() telebot.HandlerFunc {
	return func(ctx telebot.Context) error {
		userID := ctx.Sender().ID
		text := ctx.Text()

		state, err := c.getState(userID)
		if err != nil {
			return nil
		}

		switch state.EditStep {
		case CategoryEditStepEditingName:
			return c.handleEditName(ctx, userID, text, state)
		case CategoryEditStepEditingChannels:
			return c.handleEditChannels(ctx, userID, text, state)
		case CategoryEditStepEditingKeys:
			return c.handleEditKeys(ctx, userID, text, state)
		case CategoryEditStepEditingExcludeKeys:
			return c.handleEditExcludeKeys(ctx, userID, text, state)
		case CategoryEditStepEditingReplyMessage:
			return c.handleEditReplyMessage(ctx, userID, text, state)
		}

		switch state.Step {
		case CategoryStepAwaitingName:
			return c.handleCategoryName(ctx, userID, text, state)
		case CategoryStepAwaitingChannels:
			return c.handleChannels(ctx, userID, text, state)
		case CategoryStepAwaitingKeys:
			return c.handleKeys(ctx, userID, text, state)
		case CategoryStepAwaitingExcludeKeys:
			return c.handleExcludeKeys(ctx, userID, text, state)
		case CategoryStepAwaitingReplyMessage:
			return c.handleReplyMessage(ctx, userID, text, state)
		}

		return nil
	}
}

func (c *Categories) handleReplyMessage(ctx telebot.Context, userID int64, message string, state CategoryCreationState) error {
	state.Replies = append(state.Replies, message)
	state.Step = CategoryStepAwaitingActions

	if err := c.saveState(userID, state); err != nil {
		return err
	}

	replyMarkup := &telebot.ReplyMarkup{}
	finishBtn := replyMarkup.Data("Завершить настройку", "finish_setup")
	addAnotherBtn := replyMarkup.Data("Добавить ещё сообщение", "add_message")
	replyMarkup.Inline(replyMarkup.Row(finishBtn, addAnotherBtn))

	return ctx.Reply("Сообщение сохранено.", replyMarkup)
}

func (c *Categories) handleCategoryName(ctx telebot.Context, userID int64, name string, state CategoryCreationState) error {
	state.Name = name
	state.Step = CategoryStepAwaitingChannels

	if err := c.saveState(userID, state); err != nil {
		return err
	}

	return ctx.Reply("Отправьте ссылки на чаты или каналы, из которых нужно собирать сообщения. Можно в одном сообщении через запятую")
}

func (c *Categories) handleChannels(ctx telebot.Context, userID int64, channelsText string, state CategoryCreationState) error {
	channels := parseCommaSeparated(channelsText)

	for _, channel := range channels {
		if !strings.Contains(channel, "t.me") && !strings.HasPrefix(channel, "@") {
			return ctx.Reply("Ошибка: ссылка '" + channel + "' не содержит t.me или не начинается с @\n\nВведите правильные ссылки на каналы:")
		}
	}

	state.Channels = append(state.Channels, channels...)
	state.Step = CategoryStepAwaitingKeys

	if err := c.saveState(userID, state); err != nil {
		return err
	}

	return ctx.Reply("Введите ключевые слова (через запятую), по которым будем искать сообщения. Пример: инвестор, партнер, вложения")
}

func (c *Categories) handleKeys(ctx telebot.Context, userID int64, keysText string, state CategoryCreationState) error {
	keys := parseCommaSeparated(keysText)
	state.Keys = keys
	state.Step = CategoryStepAwaitingExcludeKeys

	if err := c.saveState(userID, state); err != nil {
		return err
	}

	replyMarkup := &telebot.ReplyMarkup{}
	skipBtn := replyMarkup.Data("Пропустить", "skip")
	replyMarkup.Inline(replyMarkup.Row(skipBtn))

	return ctx.Reply(
		"Введите минус-слова (если нужно). Пример: шутка, мем, оффтоп. Или нажмите 'Пропустить'",
		replyMarkup,
	)
}

func (c *Categories) handleExcludeKeys(ctx telebot.Context, userID int64, excludeText string, state CategoryCreationState) error {
	if strings.ToLower(excludeText) == "пропустить" {
		state.ExcludeKeys = []string{}
	} else {
		state.ExcludeKeys = parseCommaSeparated(excludeText)
	}

	state.Step = CategoryStepAwaitingActions

	if err := c.saveState(userID, state); err != nil {
		return err
	}

	replyMarkup := &telebot.ReplyMarkup{}
	addMessageBtn := replyMarkup.Data("Добавить сообщение", "add_message")
	notifyBtn := replyMarkup.Data("Настроить уведомления", "setup_notify")
	replyMarkup.Inline(
		replyMarkup.Row(addMessageBtn, notifyBtn),
	)

	return ctx.Reply(
		fmt.Sprintf("Категория \"%s\" готова\nХотите добавить сообщение для рассылки или настроить уведомления?", state.Name),
		replyMarkup,
	)
}

func (c *Categories) saveState(userID int64, state CategoryCreationState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return c.session.Set(context.Background(), fmt.Sprintf("category_creation_%d", userID), data)
}

func (c *Categories) getState(userID int64) (CategoryCreationState, error) {
	var state CategoryCreationState
	data, err := c.session.Get(context.Background(), fmt.Sprintf("category_creation_%d", userID))
	if err != nil {
		return state, err
	}

	err = json.Unmarshal(data, &state)
	return state, err
}

func (c *Categories) clearState(userID int64) error {
	return c.session.Delete(context.Background(), fmt.Sprintf("category_creation_%d", userID))
}

func parseCommaSeparated(text string) []string {
	items := strings.Split(text, ",")
	mapResult := make(map[string]struct{}, len(items))

	for _, item := range items {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" {
			mapResult[trimmed] = struct{}{}
		}
	}

	result := slices.Collect(maps.Keys(mapResult))

	return result
}

func makeChannelsDTO(channelUrls []string) []models.CreateChannelDTO {
	channels := make([]models.CreateChannelDTO, 0, len(channelUrls))

	for _, url := range channelUrls {
		channels = append(channels, models.CreateChannelDTO{
			URL: url,
		})
	}

	return channels
}

func makeKeysDTO(includeKeys []string, excludeKeys []string) []models.CreateKeyDTO {
	var keys []models.CreateKeyDTO

	for _, value := range includeKeys {
		keys = append(keys, models.CreateKeyDTO{
			Value: value,
			Type:  models.IncludeKeyType,
		})
	}

	for _, value := range excludeKeys {
		keys = append(keys, models.CreateKeyDTO{
			Value: value,
			Type:  models.ExcludeKeyType,
		})
	}

	return keys
}

func (c *Categories) createFullCategory(state CategoryCreationState) error {
	repliesDTO := make([]models.CreateReplyDTO, 0, len(state.Replies))

	for _, reply := range state.Replies {
		repliesDTO = append(repliesDTO, models.CreateReplyDTO{
			Value: reply,
		})
	}

	dto := models.CreateFullCategoryDTO{
		CreateCategoryDTO: models.CreateCategoryDTO{
			Name:         state.Name,
			CompanyID:    state.CompanyID,
			Notification: state.NotifyBot,
		},
		Channels: makeChannelsDTO(state.Channels),
		Keys:     makeKeysDTO(state.Keys, state.ExcludeKeys),
		Replies:  repliesDTO,
	}

	_, err := c.categoryService.Create(context.Background(), dto)
	return err
}

func (c *Categories) showFinalSetup(ctx telebot.Context, state CategoryCreationState) error {
	infoText := fmt.Sprintf("Проверьте корректность данных для категории \"%s\":\n\nПри обнаружении некорректных данных выбирете необходимую кнопку\n\n", state.Name)

	infoText += "Список каналов и чатов:\n"
	for i, channel := range state.Channels {
		infoText += fmt.Sprintf("%d. %s\n", i+1, channel)
	}

	infoText += "\nКлючевые слова:\n"
	for i, key := range state.Keys {
		infoText += fmt.Sprintf("%d. %s\n", i+1, key)
	}

	infoText += "\nМинус-слова:\n"
	if len(state.ExcludeKeys) > 0 {
		for i, key := range state.ExcludeKeys {
			infoText += fmt.Sprintf("%d. %s\n", i+1, key)
		}
	} else {
		infoText += "Не указаны\n"
	}

	infoText += "\nСообщения для рассылки:\n"
	if len(state.Replies) > 0 {
		for i, reply := range state.Replies {
			infoText += fmt.Sprintf("%d. %s\n", i+1, reply)
		}
	} else {
		infoText += "Не указаны\n"
	}

	infoText += fmt.Sprintf("\n Уведомления в боте: %s\n", map[bool]string{true: "Включены", false: "Выключены"}[state.NotifyBot])

	replyMarkup := &telebot.ReplyMarkup{}
	startBtn := replyMarkup.Data("Запустить парсинг", "start_parsing")
	editNameBtn := replyMarkup.Data("✏️Название", "edit_name")
	editChannelsBtn := replyMarkup.Data("✏️Каналы", "edit_channels")
	editKeysBtn := replyMarkup.Data("✏️Ключевые слова", "edit_keys")
	editExcludeBtn := replyMarkup.Data("✏️Минус-слова", "edit_exclude")
	editRepliesBtn := replyMarkup.Data("✏️Сообщения", "edit_replies")
	deleteBtn := replyMarkup.Data("🗑Удалить", "delete_category")

	replyMarkup.Inline(
		replyMarkup.Row(startBtn),
		replyMarkup.Row(editNameBtn, editChannelsBtn),
		replyMarkup.Row(editKeysBtn, editExcludeBtn),
		replyMarkup.Row(editRepliesBtn),
		replyMarkup.Row(deleteBtn),
	)

	return ctx.Send(infoText, replyMarkup)
}

func (c *Categories) handleEditName(ctx telebot.Context, userID int64, name string, state CategoryCreationState) error {
	state.Name = name
	state.EditStep = ""

	if err := c.saveState(userID, state); err != nil {
		return err
	}

	if err := ctx.Reply("Название обновлено"); err != nil {
		return nil
	}

	return c.showFinalSetup(ctx, state)
}

func (c *Categories) handleEditChannels(ctx telebot.Context, userID int64, channelsText string, state CategoryCreationState) error {
	channels := parseCommaSeparated(channelsText)

	for _, channel := range channels {
		if !strings.Contains(channel, "t.me") && !strings.HasPrefix(channel, "@") {
			return ctx.Reply("Ошибка: ссылка '" + channel + "' не содержит t.me или не начинается с @\n\nВведите правильные ссылки на каналы:")
		}
	}

	state.Channels = append(state.Channels, channels...)
	state.EditStep = ""

	if err := c.saveState(userID, state); err != nil {
		return err
	}

	if err := ctx.Reply("Каналы обновлены"); err != nil {
		return err
	}
	return c.showFinalSetup(ctx, state)
}

func (c *Categories) handleEditKeys(ctx telebot.Context, userID int64, keysText string, state CategoryCreationState) error {
	keys := parseCommaSeparated(keysText)
	state.Keys = keys
	state.EditStep = ""

	if err := c.saveState(userID, state); err != nil {
		return err
	}

	if err := ctx.Reply("Ключевые слова обновлены"); err != nil {
		return err
	}
	return c.showFinalSetup(ctx, state)
}

func (c *Categories) handleEditExcludeKeys(ctx telebot.Context, userID int64, excludeText string, state CategoryCreationState) error {

	if strings.ToLower(excludeText) == "пропустить" {
		state.ExcludeKeys = []string{}
	} else {
		state.ExcludeKeys = parseCommaSeparated(excludeText)
	}

	state.EditStep = ""

	if err := c.saveState(userID, state); err != nil {
		return err
	}

	if err := ctx.Reply("Минус-слова обновлены"); err != nil {
		return err
	}
	return c.showFinalSetup(ctx, state)
}

func (c *Categories) handleEditReplyMessage(ctx telebot.Context, userID int64, message string, state CategoryCreationState) error {
	state.Replies = append(state.Replies, message)
	state.EditStep = ""

	if err := c.saveState(userID, state); err != nil {
		return err
	}

	if err := ctx.Reply("Сообщение добавлено"); err != nil {
		return err
	}
	return c.showFinalSetup(ctx, state)
}
