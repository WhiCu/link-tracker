package tg

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/telegram"
	"go.uber.org/fx"
)

type Service interface {
	RegisterChat(ctx context.Context, chatID int64) error
	DeleteChat(ctx context.Context, chatID int64) error
	GetLinks(ctx context.Context, chatID int64, tags []string) ([]domain.Link, error)
	AddLink(ctx context.Context, chatID int64, link url.URL, tags, filters []string) (*domain.Link, error)
	DeleteLink(ctx context.Context, chatID int64, link url.URL) (*domain.Link, error)
	AddLinkTag(ctx context.Context, ChatID int64, linkURL url.URL, tag string) error
	RemoveLinkTag(ctx context.Context, ChatID int64, linkURL url.URL, tag string) error
}

func New(appCtx context.Context, cfg config.TelegramServerConfig, log *slog.Logger, lc fx.Lifecycle, svc Service) (*telegram.Bot, error) {
	b, err := telegram.New(appCtx, cfg, log)
	if err != nil {
		return nil, fmt.Errorf("create telegram bot: %w", err)
	}

	b.SetUnknownCommandHandler(func(message telegram.Message, send telegram.Send) error {
		return send(message.Chat.ID, "Неизвестная команда. Используйте /help для списка доступных команд.")
	})

	b.SetDefaultTextHandler(func(message telegram.Message, send telegram.Send) error {
		return send(message.Chat.ID, "Используйте /help для списка доступных команд.")
	})

	registerStartCommand(appCtx, b, log, svc)
	registerCancelCommand(b)
	registerTrackCommand(appCtx, b, svc)
	registerUntrackCommand(appCtx, b, svc)
	registerAddTagCommand(appCtx, b, svc)
	registerRemoveTagCommand(appCtx, b, svc)
	registerListCommand(appCtx, b, svc)

	b.EnableHelpCommand()

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			log.Info("bot starting")
			go func() {
				if runErr := b.Run(); runErr != nil {
					log.Error("bot run failed", slog.Any("error", runErr))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("bot stopping")
			return b.Stop(ctx)
		},
	})

	return b, nil
}

func registerStartCommand(ctx context.Context, b *telegram.Bot, log *slog.Logger, svc Service) {
	b.AddCommand("start", "Зарегистрироваться и начать работу", func(message telegram.Message, send telegram.Send) error {
		log.Info("bot started by user", slog.String("username", message.From.UserName))

		if err := svc.RegisterChat(ctx, message.Chat.ID); err != nil {
			return send(message.Chat.ID, fmt.Sprintf("Ошибка регистрации: %s", err.Error()))
		}

		return send(message.Chat.ID,
			"Добро пожаловать! Вы успешно зарегистрировались.\nИспользуйте /help для списка доступных команд.")
	})
}

func registerCancelCommand(b *telegram.Bot) {
	b.AddCommand("cancel", "Отменить текущую операцию", func(message telegram.Message, send telegram.Send) error {
		b.Data.Clear(message.Chat.ID)
		return send(message.Chat.ID, "Операция отменена.")
	})
}

func registerTrackCommand(ctx context.Context, b *telegram.Bot, svc Service) {
	trackCmd := b.AddCommand("track", "Начать отслеживание ссылки", func(message telegram.Message, send telegram.Send) error {
		b.Data.Clear(message.Chat.ID)
		return send(message.Chat.ID, "Отправьте ссылку для отслеживания (или /cancel для отмены):")
	})

	trackLinkStep := trackCmd.ThenText(handleTrackURL(b))

	trackLinkStep.ThenCommand("skip", "Пропустить теги", handleTrackAddNoTags(ctx, b, svc))
	trackLinkStep.ThenText(handleTrackAddWithTags(ctx, b, svc))
}

func handleTrackURL(b *telegram.Bot) telegram.Handler {
	return func(msg telegram.Message, send telegram.Send) error {
		text := strings.TrimSpace(msg.Text)
		if _, err := url.ParseRequestURI(text); err != nil {
			if sendErr := send(msg.Chat.ID, "Некорректная ссылка. Попробуйте ещё раз (или /cancel для отмены):"); sendErr != nil {
				return sendErr
			}
			return telegram.ErrStay
		}
		b.Data.Set(msg.Chat.ID, "track_url", text)
		return send(msg.Chat.ID,
			"Введите теги через запятую (например: работа, баг, документация)\nИли отправьте /skip чтобы пропустить:")
	}
}

func handleTrackAddNoTags(ctx context.Context, b *telegram.Bot, svc Service) telegram.Handler {
	return func(msg telegram.Message, send telegram.Send) error {
		parsedURL := popTrackURL(b, msg.Chat.ID)

		link, err := svc.AddLink(ctx, msg.Chat.ID, *parsedURL, nil, nil)
		if err != nil {
			return send(msg.Chat.ID, fmt.Sprintf("Ошибка: %s", err.Error()))
		}

		return send(msg.Chat.ID, fmt.Sprintf("Ссылка %s добавлена в отслеживание.", link.URL.String()))
	}
}

func handleTrackAddWithTags(ctx context.Context, b *telegram.Bot, svc Service) telegram.Handler {
	return func(msg telegram.Message, send telegram.Send) error {
		parsedURL := popTrackURL(b, msg.Chat.ID)
		tags := parseTags(msg.Text)

		link, err := svc.AddLink(ctx, msg.Chat.ID, *parsedURL, tags, nil)
		if err != nil {
			return send(msg.Chat.ID, fmt.Sprintf("Ошибка: %s", err.Error()))
		}

		text := fmt.Sprintf("Ссылка %s добавлена в отслеживание.", link.URL.String())
		if len(tags) > 0 {
			text += fmt.Sprintf("\nТеги: %s", strings.Join(tags, ", "))
		}
		return send(msg.Chat.ID, text)
	}
}

func registerUntrackCommand(ctx context.Context, b *telegram.Bot, svc Service) {
	untrackCmd := b.AddCommand("untrack", "Прекратить отслеживание ссылки", func(message telegram.Message, send telegram.Send) error {
		b.Data.Clear(message.Chat.ID)
		return send(message.Chat.ID, "Отправьте ссылку для удаления из отслеживания (или /cancel для отмены):")
	})

	untrackCmd.ThenText(func(msg telegram.Message, send telegram.Send) error {
		text := strings.TrimSpace(msg.Text)
		b.Data.Clear(msg.Chat.ID)

		parsedURL, err := url.ParseRequestURI(text)
		if err != nil {
			return send(msg.Chat.ID, "Некорректная ссылка.")
		}

		link, err := svc.DeleteLink(ctx, msg.Chat.ID, *parsedURL)
		if err != nil {
			return send(msg.Chat.ID, fmt.Sprintf("Ошибка: %s", err.Error()))
		}

		return send(msg.Chat.ID, fmt.Sprintf("Ссылка %s удалена из отслеживания.", link.URL.String()))
	})
}

func registerAddTagCommand(ctx context.Context, b *telegram.Bot, svc Service) {
	addTagCmd := b.AddCommand("addtag", "Добавить тег к существующей ссылке", func(message telegram.Message, send telegram.Send) error {
		b.Data.Clear(message.Chat.ID)
		return send(message.Chat.ID, "Отправьте ссылку, к которой нужно добавить тег (или /cancel для отмены):")
	})

	urlStep := addTagCmd.ThenText(func(msg telegram.Message, send telegram.Send) error {
		text := strings.TrimSpace(msg.Text)
		if _, err := url.ParseRequestURI(text); err != nil {
			if sendErr := send(msg.Chat.ID, "Некорректная ссылка. Попробуйте ещё раз (или /cancel для отмены):"); sendErr != nil {
				return sendErr
			}
			return telegram.ErrStay
		}

		b.Data.Set(msg.Chat.ID, "addtag_url", text)
		return send(msg.Chat.ID, "Введите тег для добавления:")
	})

	urlStep.ThenText(func(msg telegram.Message, send telegram.Send) error {
		tag := strings.TrimSpace(msg.Text)
		if tag == "" {
			if sendErr := send(msg.Chat.ID, "Тег не может быть пустым. Введите тег ещё раз:"); sendErr != nil {
				return sendErr
			}
			return telegram.ErrStay
		}

		parsedURL := popURLByKey(b, msg.Chat.ID, "addtag_url")
		if parsedURL == nil {
			return send(msg.Chat.ID, "Не удалось прочитать ссылку. Повторите команду /addtag")
		}

		if err := svc.AddLinkTag(ctx, msg.Chat.ID, *parsedURL, tag); err != nil {
			return send(msg.Chat.ID, fmt.Sprintf("Ошибка: %s", err.Error()))
		}

		return send(msg.Chat.ID, fmt.Sprintf("Тег %q добавлен к ссылке %s.", tag, parsedURL.String()))
	})
}

func registerRemoveTagCommand(ctx context.Context, b *telegram.Bot, svc Service) {
	removeTagCmd := b.AddCommand("removetag", "Удалить тег у существующей ссылки", func(message telegram.Message, send telegram.Send) error {
		b.Data.Clear(message.Chat.ID)
		return send(message.Chat.ID, "Отправьте ссылку, у которой нужно удалить тег (или /cancel для отмены):")
	})

	urlStep := removeTagCmd.ThenText(func(msg telegram.Message, send telegram.Send) error {
		text := strings.TrimSpace(msg.Text)
		if _, err := url.ParseRequestURI(text); err != nil {
			if sendErr := send(msg.Chat.ID, "Некорректная ссылка. Попробуйте ещё раз (или /cancel для отмены):"); sendErr != nil {
				return sendErr
			}
			return telegram.ErrStay
		}

		b.Data.Set(msg.Chat.ID, "removetag_url", text)
		return send(msg.Chat.ID, "Введите тег для удаления:")
	})

	urlStep.ThenText(func(msg telegram.Message, send telegram.Send) error {
		tag := strings.TrimSpace(msg.Text)
		if tag == "" {
			if sendErr := send(msg.Chat.ID, "Тег не может быть пустым. Введите тег ещё раз:"); sendErr != nil {
				return sendErr
			}
			return telegram.ErrStay
		}

		parsedURL := popURLByKey(b, msg.Chat.ID, "removetag_url")
		if parsedURL == nil {
			return send(msg.Chat.ID, "Не удалось прочитать ссылку. Повторите команду /removetag")
		}

		if err := svc.RemoveLinkTag(ctx, msg.Chat.ID, *parsedURL, tag); err != nil {
			return send(msg.Chat.ID, fmt.Sprintf("Ошибка: %s", err.Error()))
		}

		return send(msg.Chat.ID, fmt.Sprintf("Тег %q удалён у ссылки %s.", tag, parsedURL.String()))
	})
}

func registerListCommand(ctx context.Context, b *telegram.Bot, svc Service) {
	listCmd := b.AddCommand("list", "Список отслеживаемых ссылок", func(message telegram.Message, send telegram.Send) error {
		b.Data.Clear(message.Chat.ID)
		return send(message.Chat.ID, "Введите теги через запятую для фильтрации (или /skip чтобы показать все):")
	})

	listCmd.ThenCommand("skip", "Показать все ссылки", func(msg telegram.Message, send telegram.Send) error {
		b.Data.Clear(msg.Chat.ID)
		return showLinks(ctx, svc, msg.Chat.ID, nil, send)
	})

	listCmd.ThenText(func(msg telegram.Message, send telegram.Send) error {
		b.Data.Clear(msg.Chat.ID)
		return showLinks(ctx, svc, msg.Chat.ID, parseTags(msg.Text), send)
	})
}

func showLinks(ctx context.Context, svc Service, chatID int64, tags []string, send telegram.Send) error {
	links, err := svc.GetLinks(ctx, chatID, tags)
	if err != nil {
		return send(chatID, fmt.Sprintf("Ошибка: %s", err.Error()))
	}

	if len(links) == 0 {
		if len(tags) > 0 {
			return send(chatID, fmt.Sprintf("Нет ссылок с тегами: %s", strings.Join(tags, ", ")))
		}
		return send(chatID, "Список отслеживаемых ссылок пуст.")
	}

	var sb strings.Builder
	fmt.Fprintln(&sb, "Отслеживаемые ссылки:")
	for i, l := range links {
		fmt.Fprintf(&sb, "%d. %s", i+1, l.URL.String())
		if len(l.Tags) > 0 {
			fmt.Fprintf(&sb, " [%s]", strings.Join(l.Tags, ", "))
		}
		fmt.Fprintln(&sb)
	}

	return send(chatID, sb.String())
}

func popTrackURL(b *telegram.Bot, chatID int64) *url.URL {
	rawURL := b.Data.Get(chatID, "track_url")
	b.Data.Clear(chatID)
	parsed, _ := url.ParseRequestURI(rawURL)
	return parsed
}

func popURLByKey(b *telegram.Bot, chatID int64, key string) *url.URL {
	rawURL := b.Data.Get(chatID, key)
	b.Data.Clear(chatID)
	parsed, _ := url.ParseRequestURI(rawURL)
	return parsed
}

func parseTags(text string) []string {
	raw := strings.Split(text, ",")
	tags := make([]string, 0, len(raw))
	for _, t := range raw {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}
