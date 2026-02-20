# LinkTracker

Telegram-бот для отслеживания изменений на веб-страницах.

![bot running](/.gitlab/bot.gif)

## Возможности

- `/start` — приветствие и начало работы с ботом
- `/help` — список доступных команд
- Автоматическая регистрация команд в меню Telegram (`setMyCommands`)
- Ответ на неизвестные команды с подсказкой

## Структура проекта

```
cmd/bot/          — точка входа Telegram-бота
internal/
  application/bot — сервер бота, регистрация команд
  di/             — dependency injection (uber/fx)
  infrastructure/
    config/       — загрузка конфигурации (cleanenv)
    logger/       — структурное логирование (slog + lumberjack)
    telegram/     — обёртка над telegram-bot-api + worker pool
pkg/workerpool/   — generic worker pool
config/           — конфигурационные файлы
```

## Требования

- Go 1.25.1+
- Telegram Bot токен (получить у [@BotFather](https://t.me/BotFather))

## Конфигурация

> [!IMPORTANT]
> Хоть в программе и предусмотрен дефолтный путь до конфига, рекомендуется его передавать через переменную окружения.

Основные настройки находятся в `config/config.yaml`. Токен бота передаётся через переменную окружения(также можно воспользоваться .env файлом в корне проекта).:

```bash
export TELEGRAM_TOKEN=<ваш_токен>
export PATH_CONFIG=config/config.yaml
```

## Запуск

> [!NOTE]
> Для запуска можно также воспользоваться [taskfile](https://taskfile.dev/).

### Локально

```bash
# Сборка
make build

# Запуск
TELEGRAM_TOKEN=<токен> PATH_CONFIG=config/config.yaml ./bin/bot
```

### Docker

```bash
# Сборка образа
docker build -t link-tracker .

# Запуск
docker run -e TELEGRAM_TOKEN=<токен> link-tracker
# или
docker run --env-file .env link-tracker
```

## Тесты

```bash
make test
```

или

```bash
go test -v ./...
```