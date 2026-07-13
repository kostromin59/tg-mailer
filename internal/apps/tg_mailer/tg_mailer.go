package tgmailer

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"time"

	"tg-mailer/configs"
	"tg-mailer/internal/api/tdclient"
	"tg-mailer/internal/events"
	"tg-mailer/internal/listeners"
	"tg-mailer/internal/repositories"
	"tg-mailer/internal/services"
	"tg-mailer/internal/transport/tgbot"
	"tg-mailer/pkg/cache"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"gopkg.in/telebot.v4"
)

func Run(cfg *configs.TGMailer) error {
	// Setup context
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Logger
	logLvl := slog.LevelInfo
	if cfg.Debug {
		logLvl = slog.LevelDebug
	}

	slog.SetDefault(
		slog.New(
			slog.NewTextHandler(
				os.Stdout,
				&slog.HandlerOptions{
					Level: logLvl,
				},
			),
		),
	)

	// Database
	pool, err := pgxpool.New(ctx, cfg.Postgres.DSN())
	if err != nil {
		return err
	}

	// Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Conn,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Redis Cache
	cache, err := cache.NewRedis(redisClient)
	if err != nil {
		return err
	}

	// App context
	appCtx, appCancel := context.WithCancel(context.Background())
	defer appCancel()

	// Events Dispatcher
	// var localEventsDispathcer *events.LocalDispatcher
	localEventsDispathcer := events.NewLocalDispatcher(appCtx)

	// Repositories
	userRepo := repositories.NewUser(pool)
	companyRepo := repositories.NewCompany(pool)
	categoryRepo := repositories.NewCategory(pool)
	accountRepo := repositories.NewAccount(pool)
	replyRepo := repositories.NewReply(pool)

	// Telebot
	tgSettings := telebot.Settings{
		ParseMode: telebot.ModeHTML,
		OnError: func(err error, ctx telebot.Context) {
			slog.Error("telebot error", slog.String("err", err.Error()))
			if err := ctx.Reply("Возникла непредвиденная ошибка. Попробуйте ещё раз."); err != nil {
				slog.Error("unable to send telebot error reply", slog.String("err", err.Error()))
			}
		},
	}

	tgSettings.Token = cfg.AuthTGBot.Token
	authTelegramBot, err := telebot.NewBot(tgSettings)
	if err != nil {
		return err
	}

	tgSettings.Token = cfg.TGBot.Token
	telegramBot, err := telebot.NewBot(tgSettings)
	if err != nil {
		return err
	}

	if err := telegramBot.SetCommands([]telebot.Command{
		{
			Text:        "/new_category",
			Description: "Создать категорию",
		},
		{
			Text:        "/edit_category",
			Description: "НЕ РАБОТАЕТ! Изменить категорию",
		},
	}); err != nil {
		return err
	}

	// Tdlib
	tdlibAuthorizer := tdclient.NewTGBotAuthorizer(authTelegramBot, cfg.AuthTGChat)
	accountsPool := tdclient.NewPool(appCtx, tdlibAuthorizer)
	tdlibHandler := tdclient.NewEventsHandler(replyRepo, accountsPool)

	// Services
	categoryService := services.NewCategory(categoryRepo, accountsPool)
	messageService := services.NewMessage(localEventsDispathcer, categoryRepo)

	// TG Handlers
	generalTGHandlers := tgbot.NewGeneral()
	companiesTGHandlers := tgbot.NewCompanies(companyRepo)
	categoriesTGHandlers := tgbot.NewCategories(telegramBot, cache, categoryService)
	notifyTGHandlers := tgbot.NewNotify(telegramBot, userRepo)

	// TG Middlewares
	validateUsersMiddleware := companiesTGHandlers.ValidateMiddleware()

	// TG Bot
	telegramBot.Handle("/start", validateUsersMiddleware(generalTGHandlers.Start()))
	telegramBot.Handle("/id", generalTGHandlers.ID())
	telegramBot.Handle("/new_category", validateUsersMiddleware(categoriesTGHandlers.Create()))
	telegramBot.Handle(telebot.OnText, validateUsersMiddleware(categoriesTGHandlers.HandleCategoryCreation()))

	// Setup local events dispatcher
	localEventsDispathcer.Start(messageService, notifyTGHandlers, tdlibHandler)

	// App WG
	wg := new(sync.WaitGroup)
	wg.Go(authTelegramBot.Start)

	// Setup accounts
	accounts, err := accountRepo.FindAll(appCtx)
	if err != nil {
		return err
	}

	if len(accounts) > 0 {
		accountSetupWG := new(sync.WaitGroup)
		for _, a := range accounts {
			accountSetupWG.Go(func() {
				client, err := accountsPool.Register(a)
				if err != nil {
					slog.Error("account register error", slog.String("id", string(a.ID)), slog.String("username", a.Username))
					return
				}

				listener := listeners.NewTdlib(localEventsDispathcer, client)
				go listener.Start(appCtx)
			})
		}
		accountSetupWG.Wait()
	}

	slog.Debug("setup done")

	// Continue app WG
	wg.Go(telegramBot.Start)
	wg.Wait()

	return nil
}
