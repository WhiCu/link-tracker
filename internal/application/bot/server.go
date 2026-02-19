package bot

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/bot"
	"go.uber.org/fx"
)

type Server struct {
	log *slog.Logger
	bot *bot.Bot
}

var numericKeyboard = tg.NewReplyKeyboard(
	tg.NewKeyboardButtonRow(
		tg.NewKeyboardButton("1"),
		tg.NewKeyboardButton("2"),
		tg.NewKeyboardButton("3"),
	),
	tg.NewKeyboardButtonRow(
		tg.NewKeyboardButton("4"),
		tg.NewKeyboardButton("5"),
		tg.NewKeyboardButton("6"),
	),
)

type SlogLogger struct {
	logger *slog.Logger
}

func (l *SlogLogger) Println(v ...interface{}) {
	l.logger.Debug(fmt.Sprint(v...))
}

func (l *SlogLogger) Printf(format string, v ...interface{}) {
	l.logger.Debug(fmt.Sprintf(format, v...))
}

func NewServer(cfg config.TelegramServerConfig, log *slog.Logger, lc fx.Lifecycle) (*Server, error) {
	bot, err := bot.New(log, cfg)
	if err != nil {
		return nil, err
	}

	bot.AddCommands("start", "Запустить бота и начать работу", func(update tg.Update) error {
		msg := tg.NewMessage(update.Message.Chat.ID, "Welcome to the bot! Use /help to see available commands.")
		_, err := bot.Send(msg)
		return err
	})
	bot.AddCommands("help", "Получить справку по командам", func(update tg.Update) error {
		msg := tg.NewMessage(update.Message.Chat.ID, "Available commands:\n/open - show numeric keyboard\n/close - hide keyboard\n/help - show this message")
		_, err := bot.Send(msg)
		return err
	})
	bot.AddCommands("open", "Показать клавиатуру", func(update tg.Update) error {
		msg := tg.NewMessage(update.Message.Chat.ID, "+")
		msg.ReplyMarkup = numericKeyboard
		_, err := bot.Send(msg)
		return err
	})
	bot.AddCommands("close", "Скрыть клавиатуру", func(update tg.Update) error {
		msg := tg.NewMessage(update.Message.Chat.ID, "-")
		msg.ReplyMarkup = tg.NewRemoveKeyboard(true)
		_, err := bot.Send(msg)
		return err
	})
	bot.Handler(func(update tg.Update) error {
		msg := tg.NewMessage(update.Message.Chat.ID, update.Message.Text)
		time.Sleep(5 * time.Second)
		_, err := bot.Send(msg)

		return err
	})

	lc.Append(
		fx.Hook{
			OnStart: func(ctx context.Context) error {
				log.Info("start")
				go bot.Run()
				return nil
			},
			OnStop: func(ctx context.Context) error {
				log.Info("stop")
				bot.StopReceivingUpdates()
				return nil
			},
		},
	)
	return &Server{log: log, bot: bot}, nil
}

// func (s *Server) Run() error {
// 	return s.bot.Run()
// }
