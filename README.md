# LinkTracker

Telegram-бот для отслеживания обновлений по ссылкам на GitHub и Stack Overflow.

Система состоит из двух микросервисов - **Bot** и **Scrapper**, которые взаимодействуют по HTTP или gRPC.

## Архитектура

```
Telegram <-> Bot (8081) <-> Scrapper (8080) <-> GitHub / StackOverflow API
```

### Bot

Telegram-интерфейс пользователя. Принимает команды, передаёт запросы в Scrapper и отображает уведомления об обновлениях.

**Команды:**

| Команда | Описание |
|---------|----------|
| `/start` | Регистрация чата |
| `/track` | Начать отслеживание ссылки (с тегами) |
| `/untrack` | Прекратить отслеживание |
| `/addtag` | Добавить тег к отслеживаемой ссылке |
| `/removetag` | Удалить тег из отслеживаемой ссылки |
| `/list` | Список отслеживаемых ссылок |
| `/help` | Справка по командам |
| `/cancel` | Отмена текущей операции |

**API:** `POST /updates` - приём уведомлений от Scrapper.

### Scrapper

Бэкенд-сервис: хранение ссылок, периодический опрос источников, отправка уведомлений в Bot.

**Поддерживаемые источники:**
- **GitHub** - новые PR и Issue в репозитории
- **Stack Overflow** - новые ответы и комментарии к вопросу

**API:**

| Метод | Путь | Описание |
|-------|------|----------|
| `POST` | `/tg-chat/{id}` | Регистрация чата |
| `DELETE` | `/tg-chat/{id}` | Удаление чата |
| `GET` | `/links` | Получить ссылки  |
| `POST` | `/links` | Добавить ссылку |
| `DELETE` | `/links` | Удалить ссылку |
| `POST` | `/links/tags` | Добавить тег к ссылке |
| `DELETE` | `/links/tags` | Удалить тег у ссылки |

**Планировщик** проверяет ссылки каждые 30 секунд (настраивается в конфиге).

## Требования

- Go 1.25.1+
- Telegram Bot токен ([@BotFather](https://t.me/BotFather))
- [Task](https://taskfile.dev/)

## Конфигурация

Основные yaml-конфиги:

- `config/bot.yaml`
- `config/scrapper.yaml`

Секреты и переменные окружения загружаются через Task из файлов:

- `.env` (в корне проекта)
- `config/.env`

Рекомендуемый вариант: заполнить `config/.env`.

Пример `config/.env`:

```dotenv
# Telegram
TELEGRAM_TOKEN=ваш_токен_бота

# External APIs (опционально)
GITHUB_TOKEN=
STACKOVERFLOW_TOKEN=

# PostgreSQL
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASS=postgres
DB_NAME=link-tracker

# App
LOG_LEVEL=debug
```

## Быстрый старт

### Вариант 1. Полностью в Docker (рекомендуется)

HTTP-режим:

```bash
# 1) Собрать образы
task docker:build

# 2) Поднять Postgres + Bot + Scrapper
task docker:up

# 3) Смотреть логи
task docker:logs
```

gRPC-режим:

```bash
# 1) Собрать образы
task docker:build:grpc

# 2) Поднять Postgres + Bot + Scrapper(gRPC)
task docker:up:grpc

# 3) Смотреть логи
task docker:logs
```

kafka-режим:

```bash

# 1) Собрать образы
task docker:build:kafka

# 2) Поднять Postgres + Bot + Scrapper(gRPC)
task docker:up:kafka

# 3) Смотреть логи
task docker:logs:service

```

Для запуска с agent'ом:

```bash

# 1) Собрать образы
task docker:build:kafka

# 2) Поднять Postgres + Bot + Scrapper(gRPC) + Agent
task docker:up:kafka:grpc

# 3) Смотреть логи
task docker:logs:service

```

Остановка:

```bash
task docker:down
```

Полный сброс контейнеров и томов:

```bash
task docker:down:v
```

Сброс данных БД (пересоздание volume):

```bash
task docker:db:reset
```

## Как пользоваться приложением

1. Откройте Telegram и найдите своего бота.
2. Выполните `/start`.
3. Воспользуйтесь командой `/help`.

## Тесты

```bash
task test
# или
make test
```

## Структура проекта

```
cmd/                    - точки входа (bot, scrapper, agent, report)
internal/
  application/bot/      - бизнес-логика бота, Telegram-хендлеры
  application/scrapper/ - бизнес-логика скраппера, планировщик
  di/                   - dependency injection (uber/fx)
  domain/               - доменные модели (Link, RawLinkUpdate)
  infrastructure/       - конфигурация, логирование, хранилище
api/                    - OpenAPI-спецификации, proto-файлы, сгенерированный код
pkg/client/             - клиенты GitHub и Stack Overflow
config/                 - конфигурационные файлы
```


## Графы зависимостей модулей

### Bot (Микросервис управления Telegram-ботом)

Граф показывает зависимости между компонентами бота: клиент Scrapper, Telegram сервис, HTTP сервер обновлений, Kafka-интеграция для fallback сценариев.

![Bot Dependency Graph](./.gitlab/bot.svg)

### Scrapper (Микросервис отслеживания ссылок)

Граф показывает архитектуру scrapper: HTTP/gRPC серверы, кэш Valkey, хранилище PostgreSQL, Kafka fallback, интеграция с GitHub и Stack Overflow, scheduler для периодического опроса, middleware rate limiting и resilient transport (retry + circuit breaker).

![Scrapper Dependency Graph](./.gitlab/scrapper.svg)

### Agent (Микросервис обработки обновлений)

Граф показывает архитектуру agent: Kafka consumer, Kafka producer, middleware и т.д.

![Agent Dependency Graph](./.gitlab/agent.svg)


## Функциональные требования

| № | Описание |
|---|----------|
| FR-1 | AI Agent должен получать события об обновлениях из Kafka |
| FR-2 | AI Agent должен выполнять фильтрацию обновлений по стоп-словам |
| FR-3 | AI Agent должен выполнять фильтрацию по исключённым авторам |
| FR-4 | AI Agent должен игнорировать обновления меньше минимальной длины |
| FR-5 | AI Agent должен выполнять суммаризацию длинных обновлений |

## Нефункциональные требования

| № | Описание |
|---|----------|
| NFR-1 | Коммуникация между сервисами осуществляется через Apache Kafka |

## Критерии оценки

| Требование | Балл | Статус
|-----------|------| -------- |
| Kafka consumer (FR-1) | 20 | ✅|
| Фильтрация (FR-2–FR-4) | 20 | ✅ |
| Суммаризация-заглушка (FR-5) | 5 | ✅ |
| Суммаризация через AI API (FR-5) | 15 | ✅ |
| Обязательные тесты | 10 | ✅ |
| Основных баллов (с заглушкой) | **55** | ✅ |
| Основных баллов (с AI API) | **65** | ✅ |
| Кросс-ревью кода (дополнительные баллы) | 10 | - |
| Максимальное количество баллов | **75** | - |

docker create --name tmp link-tracker-agent:latest
docker cp tmp:/src/bin/agent /tmp/agent
file /tmp/agent
docker rm tmp