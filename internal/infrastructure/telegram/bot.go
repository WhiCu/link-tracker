package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/workerpool"
)

type state string

type StorageState interface {
	GetState(ctx context.Context, userID int64) (state, error)
}

type Handler func(update tg.Update) error

// TODO: Переведи на fsm c интерфейсом [StorageState]
// Каждай команда Имеет уникальный id
// Все команды вычстраиваются в граф комманд
type Bot struct {
	tg.BotAPI
	timeout               int
	commands              []tg.BotCommand
	commandsHandlers      map[string]Handler
	unknownCommandHandler Handler
	handler               Handler
	wp                    *workerpool.WorkerPool[tg.Update]
	log                   *slog.Logger
	done                  chan struct{} // сигнал о завершении Run()
}

func New(log *slog.Logger, cfg config.TelegramServerConfig) (*Bot, error) {
	bot := &Bot{
		timeout:               cfg.Timeout,
		log:                   log.WithGroup("bot"),
		commandsHandlers:      make(map[string]Handler),
		unknownCommandHandler: func(update tg.Update) error { return nil },
		handler:               func(update tg.Update) error { return nil },
		done:                  make(chan struct{}),
	}

	b, err := tg.NewBotAPI(cfg.Token)
	if err != nil {
		return nil, err
	}

	tg.SetLogger(&SlogLogger{Logger: log})
	b.Debug = true
	bot.BotAPI = *b

	// TODO: перейти на проверенный воркерпул, например ants
	wp := workerpool.New(
		cfg.WorkerPool.Workers,
		func(u tg.Update) error {
			if u.Message == nil {
				return nil
			}
			log.Debug("message", slog.String("username", u.Message.From.UserName), slog.String("text", u.Message.Text))
			if u.Message.IsCommand() {
				if handler, ok := bot.commandsHandlers[u.Message.Command()]; ok {
					return handler(u)
				} else {
					return bot.unknownCommandHandler(u)
				}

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

func (b *Bot) SetUnknownCommandHandler(handler Handler) {
	b.unknownCommandHandler = handler
}

func (b *Bot) SetHandler(handler Handler) {
	b.handler = handler
}

// TODO: сделать поэффективнее, не перебирать все команды при каждом запросе помощи
func (b *Bot) EnableHelpCommand() {
	b.AddCommands("help", "Show available commands", func(update tg.Update) error {
		b.log.Debug("user requested help", slog.String("username", update.Message.From.UserName))
		msg := tg.NewMessage(update.Message.Chat.ID,
			fmt.Sprintf("Available commands:\n%s", b.getCommandList()))
		_, err := b.Send(msg)
		return err
	})
}

func (b *Bot) getCommandList() string {
	sb := &strings.Builder{}
	for _, cmd := range b.commands {
		fmt.Fprintf(sb, "/%s - %s\n", cmd.Command, cmd.Description)
	}
	return sb.String()
}

func (b *Bot) Run() error {
	defer close(b.done)

	if _, err := b.Request(tg.DeleteWebhookConfig{DropPendingUpdates: true}); err != nil {
		b.log.Warn("failed to clear pending updates", slog.String("error", err.Error()))
	}

	u := tg.NewUpdate(0)
	u.Timeout = b.timeout

	setCommandsConfig := tg.NewSetMyCommands(b.commands...)

	if _, err := b.Request(setCommandsConfig); err != nil {
		b.log.Error("failed to set bot commands", slog.String("error", err.Error()))
		return err
	}
	b.log.Info("bot commands registered successfully")

	updates := b.GetUpdatesChan(u)
	for update := range updates {
		if !b.wp.Serve(update) {
			break
		}
	}

	b.log.Info("polling stopped, waiting for workers to finish")
	b.wp.StopAndWait()
	b.log.Info("all workers finished")

	return nil
}

func (b *Bot) Stop(ctx context.Context) error {
	b.StopReceivingUpdates()

	b.log.Info("stopping pulling updates")

	select {
	case <-b.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
