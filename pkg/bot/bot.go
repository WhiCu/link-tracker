package bot

import (
	"fmt"
	"log/slog"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/bot/worker"
)

type Handler func(update tg.Update) error

type Bot struct {
	tg.BotAPI
	commands         []tg.BotCommand
	commandsHandlers map[string]Handler
	handler          Handler
	wp               *worker.WorkerPool[tg.Update]
	log              *slog.Logger
}

type SlogLogger struct {
	logger *slog.Logger
}

func (l *SlogLogger) Println(v ...interface{}) {
	l.logger.Debug(fmt.Sprint(v...))
}

func (l *SlogLogger) Printf(format string, v ...interface{}) {
	l.logger.Debug(fmt.Sprintf(format, v...))
}

func New(log *slog.Logger, cfg config.TelegramServerConfig) (bot *Bot, err error) {
	bot = &Bot{log: log.WithGroup("bot"), commandsHandlers: make(map[string]Handler), handler: func(update tg.Update) error { return nil }}
	b, err := tg.NewBotAPI(cfg.Token)
	if err != nil {
		return nil, err
	}
	tg.SetLogger(&SlogLogger{logger: log})
	b.Debug = true
	bot.BotAPI = *b

	wp := worker.NewWorkerPool(
		cfg.WorkerPool.Workers,
		func(u tg.Update) error {
			log.Debug("message", slog.String("username", u.Message.From.UserName), slog.String("text", u.Message.Text))
			if u.Message.IsCommand() {
				if handler, ok := bot.commandsHandlers[u.Message.Command()]; ok {
					return handler(u)
				} else {
					log.Debug("unknown command", slog.String("command", u.Message.Command()))
				}
				return nil
			}

			return bot.handler(u)
		},
		cfg.WorkerPool.WorkerBuf,
		log.WithGroup("worker"),
	)
	bot.wp = wp

	return bot, nil
}

func (b *Bot) AddCommands(command string, description string, handler Handler) {
	cmd := tg.BotCommand{
		Command:     command,
		Description: description,
	}
	b.commands = append(b.commands, cmd)
	b.commandsHandlers[command] = handler
}

func (b *Bot) Handler(handler Handler) {
	b.handler = handler
}

func (b *Bot) Run() error {
	u := tg.NewUpdate(0)
	u.Timeout = 60

	setCommandsConfig := tg.NewSetMyCommands(b.commands...)

	if _, err := b.Request(setCommandsConfig); err != nil {
		b.log.Error("failed to set bot commands", slog.String("error", err.Error()))
		return err
	} else {
		b.log.Info("bot commands registered successfully")
	}

	updates := b.GetUpdatesChan(u)
	for update := range updates {
		if !b.wp.Serve(update) {
			break
		}
	}
	return nil
}
