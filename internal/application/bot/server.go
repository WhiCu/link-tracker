package bot

import (
	"context"
	"fmt"
	"log/slog"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain/config"
	"go.uber.org/fx"
)

type Server struct {
	log *slog.Logger
	bot *tg.BotAPI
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

// Реализуем методы, которые требует BotLogger
func (l *SlogLogger) Println(v ...interface{}) {
	l.logger.Debug(fmt.Sprint(v...))
}

func (l *SlogLogger) Printf(format string, v ...interface{}) {
	l.logger.Debug(fmt.Sprintf(format, v...))
}

func NewServer(cfg config.TelegramServerConfig, log *slog.Logger, lc fx.Lifecycle) (*Server, error) {
	bot, err := tg.NewBotAPI(cfg.Token)
	if err != nil {
		return nil, err
	}
	tg.SetLogger(&SlogLogger{logger: log})
	bot.Debug = true

	commands := []tg.BotCommand{
		{
			Command:     "start",
			Description: "Запустить бота и начать работу",
		},
		{
			Command:     "help",
			Description: "Получить справку по командам",
		},
		{
			Command:     "open",
			Description: "Показать клавиатуру",
		},
		{
			Command:     "close",
			Description: "Скрыть клавиатуру",
		},
	}
	setCommandsConfig := tg.NewSetMyCommands(commands...)

	if _, err := bot.Request(setCommandsConfig); err != nil {
		log.Error("failed to set bot commands", slog.String("error", err.Error()))
		return nil, err
	} else {
		log.Info("bot commands registered successfully")
	}

	lc.Append(
		fx.Hook{
			OnStart: func(ctx context.Context) error {
				log.Info("start")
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

func (s *Server) Run() error {
	u := tg.NewUpdate(0)
	u.Timeout = 60

	bot := s.bot

	updates := bot.GetUpdatesChan(u)
	for update := range updates {
		if update.Message != nil {
			s.log.Info("message", slog.String("username", update.Message.From.UserName), slog.String("text", update.Message.Text))

			msg := tg.NewMessage(update.Message.Chat.ID, update.Message.Text)
			msg.ReplyToMessageID = update.Message.MessageID

			s.log.Debug("message", slog.Bool("is_command", update.Message.IsCommand()), slog.String("command", update.Message.Command()))
			if update.Message.IsCommand() {
				switch update.Message.Command() {
				case "open":
					msg := tg.NewMessage(update.Message.Chat.ID, "+")
					msg.ReplyMarkup = numericKeyboard
					bot.Send(msg)

				case "close":
					msg := tg.NewMessage(update.Message.Chat.ID, "-")
					msg.ReplyMarkup = tg.NewRemoveKeyboard(true)
					bot.Send(msg)
				case "help":
					msg := tg.NewMessage(update.Message.Chat.ID, "Available commands:\n/open - show numeric keyboard\n/close - hide keyboard\n/help - show this message")
					bot.Send(msg)
				case "start":
					msg := tg.NewMessage(update.Message.Chat.ID, "Welcome to the bot! Use /help to see available commands.")
					bot.Send(msg)
				}
				continue
			}

			bot.Send(msg)
		}
	}
	return nil
}
