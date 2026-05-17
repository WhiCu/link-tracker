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

## Механизмы надёжности и отказоустойчивости

Реализованы основные паттерны построения надёжных распределённых систем:

### Функциональные требования (FR)

| № | Требование | Описание | Статус |
|---|------------|---------|--------|
| FR-1 | Timeout | Запрос завершается ошибкой, если ответ приходит дольше установленного времени | ✅ |
| FR-2 | Retry на retryable | Повторный запрос выполняется для ошибок из списка retryable (5xx по умолчанию) | ✅ |
| FR-3 | Нет retry на non-retryable | Повторный запрос не выполняется для 4xx статусов | ✅ |
| FR-4 | Rate Limiting | HTTP 429 возвращается при превышении лимита запросов с одного IP | ✅ |
| FR-5 | Circuit Breaker OPEN | Переход в OPEN при превышении failureRateThreshold | ✅ |
| FR-6 | Circuit Breaker быстрый отказ | Вызовы завершаются немедленно без запроса в состоянии OPEN | ✅ |
| FR-7 | Circuit Breaker HALF-OPEN | После waitDurationInOpenState выполняется пробный запрос | ✅ |
| FR-8 | Circuit Breaker CLOSED | Переход в CLOSED если ошибки <= failureRateThreshold в HALF-OPEN | ✅ |
| FR-9 | Circuit Breaker возврат в OPEN | Возврат в OPEN если ошибки > failureRateThreshold в HALF-OPEN | ✅ |
| FR-10 | Fallback | Использование Kafka как fallback при недоступности HTTP | ✅ |

### Нефункциональные требования (NFR)

| № | Требование | Описание | Реализация | Статус |
|---|------------|---------|------------|--------|
| NFR-1 | Timeout конфигурируемый | Параметры задаются через YAML | `ClientConfig.Timeout` | ✅ |
| NFR-2 | Retry конфигурируемый | Количество попыток и задержка в YAML | `RetryConfig.Attempts/Delay` | ✅ |
| NFR-3 | Constant backoff | Использование стратегии constant вместо exponential | `retry.FixedDelay` | ✅ |
| NFR-4 | Retryable коды конфигурируемые | Список HTTP статусов в конфиге | `RetryConfig.RetryableStatus` | ✅ |
| NFR-5 | Circuit Breaker конфигурируемый | Параметры в YAML | `CircuitBreakerConfig.*` | ✅ |
| NFR-6 | Sliding window | Использование режима sliding window | `gobreaker.Settings` | ✅ |
| NFR-7 | Rate Limiting конфигурируемый | RPS и burst в YAML | `RateLimitConfig.*` | ✅ |
| NFR-8 | Библиотечные реализации | Использование проверенных пакетов | `avast/retry-go`, `gobreaker`, `golang.org/x/time/rate` | ✅ |



## Графы зависимостей модулей

### Bot (Микросервис управления Telegram-ботом)

Граф показывает зависимости между компонентами бота: клиент Scrapper, Telegram сервис, HTTP сервер обновлений, Kafka-интеграция для fallback сценариев.

![Bot Dependency Graph](./.gitlab/bot.svg)

### Scrapper (Микросервис отслеживания ссылок)

Граф показывает архитектуру scrapper: HTTP/gRPC серверы, кэш Valkey, хранилище PostgreSQL, Kafka fallback, интеграция с GitHub и Stack Overflow, scheduler для периодического опроса, middleware rate limiting и resilient transport (retry + circuit breaker).

![Scrapper Dependency Graph](./.gitlab/scrapper.svg)

## Критерии оценки текущего задания (Resilience Patterns)

| Требование | Балл | Статус |
|-----------|------|--------|
| **Timeout (FR-1)** | 5 | ✅ |
| **Retry (FR-2, FR-3)** | 10 | ✅ |
| **Circuit Breaker (FR-5-FR-9)** | 10 | ✅ |
| **Rate Limiting (FR-4)** | 8 | ✅ |
| **Fallback (FR-10)** | 5 | ✅ |
| **Конфигурируемость (NFR-1-NFR-7)** | 5 | ✅ |
| **Обязательные тесты** | 7 | ✅ |
| **Основных баллов** | **50** | **✅** |
| | | |
| **Exponential backoff (бонус)** | 5 | ✅ |
| **Бонусных баллов** | **5** | ? |
| **Кросс-ревью кода (доп.)** | 5 | — |
| | | |
| **Максимальное количество баллов** | **65** | — |

