package telegram

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"

	tg "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/markdown"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/pkg/workerpool"
)

var (
	ErrUnknownCommand = errors.New("unknown command")

	ErrNoTextHandler = errors.New("no text handler for this state")

	ErrChatNotFound = errors.New("chat not found")

	ErrStay = errors.New("stay in current state")
)

type Message = *tg.Message
type Send func(id int64, text string) error
type Handler func(msg Message, send Send) error

type Bot struct {
	tg.BotAPI
	timeout               int
	contextTimeout        time.Duration
	appCtx                context.Context
	botCommand            []tg.BotCommand
	unknownCommandHandler Handler
	defaultTextHandler    Handler
	wp                    *workerpool.WorkerPool[tg.Update]
	log                   *slog.Logger
	done                  chan struct{} // сигнал о завершении Run()

	root     *Command
	commands map[string]*Command
	storage  Storage      // chatID -> command.name
	Data     *DataStorage // промежуточные данные диалога
}

func New(appCtx context.Context, cfg config.TelegramServerConfig, log *slog.Logger) (*Bot, error) {

	bot := &Bot{

		timeout:        cfg.Timeout,
		contextTimeout: cfg.ContextTimeout,
		appCtx:         appCtx,
		log:            log.WithGroup("bot"),
		root:           &Command{children: make(map[string]*Command)},
		done:           make(chan struct{}),
		commands:       make(map[string]*Command),
		storage:        NewMemoryStorage(),
		Data:           NewDataStorage(),
	}

	b, err := tg.NewBotAPI(cfg.Token)
	if err != nil {
		return nil, fmt.Errorf("create telegram api: %w", err)
	}

	setLoggerErr := tg.SetLogger(&SlogLogger{Logger: log})
	if setLoggerErr != nil {
		return nil, fmt.Errorf("set logger: %w", setLoggerErr)
	}

	b.Debug = true
	bot.BotAPI = *b
	wp := workerpool.New(
		cfg.WorkerPool.Workers,
		cfg.WorkerPool.WorkerBuf,
		func(u tg.Update) error {
			if u.Message == nil {
				return nil
			}
			handleErr := bot.Handle(u.Message)
			switch {
			case errors.Is(handleErr, ErrUnknownCommand):
				return bot.unknownCommandHandler(u.Message, bot.send)
			case errors.Is(handleErr, ErrNoTextHandler):
				return bot.defaultTextHandler(u.Message, bot.send)
			case errors.Is(handleErr, ErrChatNotFound):
				return bot.unregisterChat(u.Message, bot.send)
			case errors.Is(handleErr, ErrStay):
				return nil
			}
			return handleErr
		},
		log.WithGroup("workerpool"),
	)
	bot.wp = wp

	return bot, nil
}

func (b *Bot) SendUpdate(ctx context.Context, update domain.ProcessedLinkUpdate) error {

	for _, chatID := range update.TgChatIDs {
		text := markdown.MarkdownV2Replacer(update.Description)
		msg := tg.NewMessage(chatID, text)
		msg.ParseMode = tg.ModeMarkdownV2
		if _, err := b.Send(msg); err != nil {
			b.log.ErrorContext(ctx, "failed to send update",
				slog.Int64("chatID", chatID),
				slog.Any("error", err),
			)
			return fmt.Errorf("send update to chat %d: %w", chatID, err)
		}
	}

	return nil
}

func (b *Bot) AddStartedCommand(command string, description string, handler Handler) *Command {
	c := &Command{
		name:        command,
		description: description,
		children:    make(map[string]*Command),
		cmdHandler:  handler,
		bot:         b,
	}
	b.addCommand(c)
	b.root.children[command] = c
	return c
}

func (b *Bot) AddCommand(command string, description string, handler Handler) *Command {
	c := &Command{
		name:        command,
		description: description,
		children:    make(map[string]*Command),
		cmdHandler:  handler,
		bot:         b,
	}
	b.addCommand(c)
	b.root.children[command] = c
	return c
}

func (b *Bot) Handle(msg *tg.Message) error {
	current, err := b.resolve(msg.Chat.ID)

	// fmt.Println("cur", current, "err", err)
	b.log.Debug("Resolving command", slog.String("chat_id", strconv.FormatInt(msg.Chat.ID, 10)), slog.String("state", current.name))
	if err != nil {
		return err
	}

	if msg.IsCommand() {
		return b.handleCommand(msg, current)
	}
	return b.handleText(msg, current)
}

func (b *Bot) SetUnknownCommandHandler(handler Handler) {
	b.unknownCommandHandler = handler
}

func (b *Bot) SetDefaultTextHandler(handler Handler) {
	b.defaultTextHandler = handler
}

func (b *Bot) EnableHelpCommand() {
	b.AddCommand("help", "Показать доступные команды", func(message *tg.Message, send Send) error {
		b.log.Debug("user requested help", slog.String("username", message.From.UserName))
		err := send(message.Chat.ID,
			fmt.Sprintf("Available commands:\n%s", b.getCommandList()))
		return err
	})
}

func (b *Bot) Run() error {
	defer close(b.done)

	if _, err := b.Request(tg.DeleteWebhookConfig{DropPendingUpdates: true}); err != nil {
		b.log.Warn("failed to clear pending updates", slog.String("error", err.Error()))
	}

	u := tg.NewUpdate(0)
	u.Timeout = b.timeout
	slices.SortFunc(b.botCommand, func(a tg.BotCommand, b tg.BotCommand) int {
		return strings.Compare(a.Command, b.Command)
	})
	setCommandsConfig := tg.NewSetMyCommands(b.botCommand...)

	fmt.Println("commands", b.botCommand)

	if _, err := b.Request(setCommandsConfig); err != nil {
		b.log.Error("failed to set bot commands", slog.String("error", err.Error()))
		return fmt.Errorf("set bot commands: %w", err)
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
		return fmt.Errorf("stop bot: %w", ctx.Err())
	}
}

func (b *Bot) unregisterChat(message Message, send Send) error {
	err := send(message.Chat.ID, fmt.Sprintf(`
	Вы не зарегистрированы. 
	Пожалуйста, используйте /%s для регистрации.`,
		b.root.name))
	return err
}

func (b *Bot) send(id int64, text string) error {
	text = markdown.MarkdownV2Replacer(text)
	return b.sendWithCmd(nil)(id, text)
}

func (b *Bot) sendWithCmd(_ *Command) Send {
	return func(id int64, text string) error {
		msg := tg.NewMessage(id, text)
		if _, err := b.BotAPI.Send(msg); err != nil {
			return fmt.Errorf("send message: %w", err)
		}

		return nil
	}
}

func (b *Bot) addCommand(cmd *Command) {
	botCommand := tg.BotCommand{
		Command:     cmd.name,
		Description: cmd.description,
	}
	b.botCommand = append(b.botCommand, botCommand)
	b.commands[cmd.name] = cmd
}

func (b *Bot) resolve(chatID int64) (*Command, error) {
	ctx, cancel := b.operationContext()
	defer cancel()

	name, err := b.storage.Get(ctx, chatID)

	if err != nil {
		return nil, fmt.Errorf("resolve chat state: %w", err)
	}
	node := b.commands[name]
	if node == nil {
		return b.root, nil
	}
	b.log.Debug("User change state", slog.String("After", name), slog.String("Before", node.name))
	return node, nil
}

func (b *Bot) handleCommand(msg *tg.Message, current *Command) error {
	return b.dispatchCommand(msg, msg.Command(), current)
}

func (b *Bot) dispatchCommand(msg *tg.Message, cmd string, current *Command) error {
	if child, ok := current.children[cmd]; ok {
		return b.executeCommand(msg, child)
	}

	if current != b.root {
		b.Data.Clear(msg.Chat.ID)
		if child, ok := b.root.children[cmd]; ok {
			return b.executeCommand(msg, child)
		}
	}

	return ErrUnknownCommand
}

func (b *Bot) executeCommand(msg *tg.Message, child *Command) error {
	if child.cmdHandler != nil {
		if err := child.cmdHandler(msg, b.sendWithCmd(child)); err != nil {
			return err
		}
	}

	ctx, cancel := b.operationContext()
	defer cancel()

	if err := b.storage.Set(ctx, msg.Chat.ID, child.name); err != nil {
		return fmt.Errorf("save command state: %w", err)
	}

	return nil
}

func (b *Bot) handleText(msg *tg.Message, current *Command) error {
	if current.textHandler == nil {
		return ErrNoTextHandler
	}
	if err := current.textHandler(msg, b.sendWithCmd(current.textNext)); err != nil {
		return err
	}

	ctx, cancel := b.operationContext()
	defer cancel()

	if current.textNext != nil {
		if err := b.storage.Set(ctx, msg.Chat.ID, current.textNext.name); err != nil {
			return fmt.Errorf("save next text state: %w", err)
		}

		return nil
	}
	if err := b.storage.Delete(ctx, msg.Chat.ID); err != nil {
		return fmt.Errorf("clear text state: %w", err)
	}

	return nil
}

func (b *Bot) operationContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(b.appCtx, b.contextTimeout)
}

func (b *Bot) getCommandList() string {
	cmds := make([]*Command, 0, len(b.commands))

	for _, cmd := range b.commands {
		if cmd.unhelp {
			continue
		}
		cmds = append(cmds, cmd)
	}
	slices.SortFunc(cmds, func(a, b *Command) int {
		return strings.Compare(a.name, b.name)
	})

	sb := &strings.Builder{}
	for _, cmd := range cmds {
		fmt.Fprintf(sb, "/%s - %s\n", cmd.name, cmd.description)
	}
	return sb.String()
}
