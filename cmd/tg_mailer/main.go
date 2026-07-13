package main

import (
	"log/slog"

	"tg-mailer/configs"
	tgmailer "tg-mailer/internal/apps/tg_mailer"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

func main() {
	defer func() {
		if err := recover(); err != nil {
			slog.Error("panic", slog.Any("err", err))
		}
	}()

	if err := godotenv.Load(".env"); err != nil {
		slog.Warn(".env not found", slog.String("err", err.Error()))
	}

	var cfg configs.TGMailer
	if err := envconfig.Process("", &cfg); err != nil {
		panic(err)
	}

	if err := tgmailer.Run(&cfg); err != nil {
		panic(err)
	}
}
