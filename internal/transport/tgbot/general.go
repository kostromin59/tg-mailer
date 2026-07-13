package tgbot

import (
	"fmt"

	"gopkg.in/telebot.v4"
)

type General struct{}

func NewGeneral() *General {
	return &General{}
}

func (g *General) Start() telebot.HandlerFunc {
	return func(ctx telebot.Context) error {
		return ctx.Reply("Добро пожаловать! Для создания категории парсинга воспользуйтесь командой /new_category")
	}
}

func (g *General) ID() telebot.HandlerFunc {
	return func(ctx telebot.Context) error {
		return ctx.Reply(fmt.Sprintf("Ваш ID: <code>%d</code>", ctx.Sender().ID))
	}
}
