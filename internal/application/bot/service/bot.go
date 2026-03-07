package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/telegram"
	"go.uber.org/fx"
)

func NewBot(cfg config.TelegramServerConfig, log *slog.Logger, lc fx.Lifecycle, svc *Service) (*telegram.Bot, error) {
	b, err := telegram.New(cfg, log)
	if err != nil {
		return nil, err
	}

	b.SetUnknownCommandHandler(func(message *tg.Message) error {
		msg := tg.NewMessage(message.Chat.ID, "Неизвестная команда. Используйте /help для списка доступных команд.")
		_, err := b.Send(msg)
		return err
	})

	b.AddCommands("start", "Запустить бота", func(message *tg.Message) error {
		log.Info("bot started by user", slog.String("username", message.From.UserName))

		if err := svc.RegisterChat(context.Background(), message.Chat.ID); err != nil {
			log.Error("failed to register chat", slog.Any("error", err))
		}

		msg := tg.NewMessage(message.Chat.ID, "Добро пожаловать! Используйте /help для списка доступных команд.")
		_, err := b.Send(msg)
		return err
	})

	b.AddCommands("track", "Начать отслеживание ссылки", func(message *tg.Message) error {
		msg := tg.NewMessage(message.Chat.ID, "Отправьте ссылку для отслеживания:")
		_, err := b.Send(msg)
		return err
	})

	b.AddCommands("untrack", "Прекратить отслеживание ссылки", func(message *tg.Message) error {
		msg := tg.NewMessage(message.Chat.ID, "Отправьте ссылку для удаления из отслеживания:")
		_, err := b.Send(msg)
		return err
	})

	b.AddCommands("list", "Список отслеживаемых ссылок", func(message *tg.Message) error {
		chatID := message.Chat.ID
		args := message.CommandArguments()
		tag := strings.TrimSpace(args)

		links, err := svc.GetLinks(context.Background(), chatID, tag)
		if err != nil {
			msg := tg.NewMessage(chatID, fmt.Sprintf("Ошибка: %s", err.Error()))
			_, err := b.Send(msg)
			return err
		}

		if len(links) == 0 {
			text := "Список отслеживаемых ссылок пуст."
			if tag != "" {
				text = fmt.Sprintf("Нет ссылок с тегом \"%s\".", tag)
			}
			msg := tg.NewMessage(chatID, text)
			_, err := b.Send(msg)
			return err
		}

		var sb strings.Builder
		sb.WriteString("Отслеживаемые ссылки:\n\n")
		for i, l := range links {
			sb.WriteString(fmt.Sprintf("%d. %s", i+1, l.URL.String()))
			if len(l.Tags) > 0 {
				sb.WriteString(fmt.Sprintf(" [%s]", strings.Join(l.Tags, ", ")))
			}
			sb.WriteString("\n")
		}

		msg := tg.NewMessage(chatID, sb.String())
		_, err = b.Send(msg)
		return err
	})

	b.SetHandler(func(message *tg.Message) error {
		log.Info("message received", slog.String("username", message.From.UserName), slog.String("text", message.Text))
		msg := tg.NewMessage(message.Chat.ID, message.Text)
		_, err := b.Send(msg)
		return err
	})

	b.EnableHelpCommand()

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

	return b, nil
}
