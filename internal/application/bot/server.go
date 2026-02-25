package bot

import (
	"context"
	"log/slog"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/telegram"
	"go.uber.org/fx"
)

type Server struct {
	log *slog.Logger
	bot *telegram.Bot
}

// var numericKeyboard = tg.NewReplyKeyboard(
// 	tg.NewKeyboardButtonRow(
// 		tg.NewKeyboardButton("1"),
// 		tg.NewKeyboardButton("2"),
// 		tg.NewKeyboardButton("3"),
// 	),
// 	tg.NewKeyboardButtonRow(
// 		tg.NewKeyboardButton("4"),
// 		tg.NewKeyboardButton("5"),
// 		tg.NewKeyboardButton("6"),
// 	),
// )

func NewServer(cfg config.TelegramServerConfig, log *slog.Logger, lc fx.Lifecycle) (*Server, error) {
	b, err := telegram.New(log, cfg)
	if err != nil {
		return nil, err
	}

	b.SetUnknownCommandHandler(func(update tg.Update) error {
		msg := tg.NewMessage(update.Message.Chat.ID, "Unknown command. Use /help to see available commands.")
		_, err := b.Send(msg)
		return err
	})
	b.AddCommands("start", "Запустить бота и начать работу", func(update tg.Update) error {
		log.Info("bot started by user", slog.String("username", update.Message.From.UserName))
		msg := tg.NewMessage(update.Message.Chat.ID, "Welcome to the bot! Use /help to see available commands.")
		_, err := b.Send(msg)
		return err
	})
	b.AddCommands("help", "Получить справку по командам", func(update tg.Update) error {
		log.Info("user requested help", slog.String("username", update.Message.From.UserName))
		msg := tg.NewMessage(update.Message.Chat.ID, `
		Available commands:
		/help - show this message
		/start - start the bot`)
		//
		// /open - show numeric keyboard
		// /close - hide keyboard
		_, err := b.Send(msg)
		return err
	})
	// b.AddCommands("open", "Показать клавиатуру", func(update tg.Update) error {
	// 	msg := tg.NewMessage(update.Message.Chat.ID, "+")
	// 	msg.ReplyMarkup = numericKeyboard
	// 	_, err := b.Send(msg)
	// 	return err
	// })
	// b.AddCommands("close", "Скрыть клавиатуру", func(update tg.Update) error {
	// 	msg := tg.NewMessage(update.Message.Chat.ID, "-")
	// 	msg.ReplyMarkup = tg.NewRemoveKeyboard(true)
	// 	_, err := b.Send(msg)
	// 	return err
	// })
	b.SetHandler(func(update tg.Update) error {
		log.Info("message received", slog.String("username", update.Message.From.UserName), slog.String("text", update.Message.Text))
		msg := tg.NewMessage(update.Message.Chat.ID, update.Message.Text)
		_, err := b.Send(msg)
		return err
	})

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("bot starting")
			go b.Run()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("bot stopping")
			return b.Stop(ctx)
		},
	})

	return &Server{log: log, bot: b}, nil
}
