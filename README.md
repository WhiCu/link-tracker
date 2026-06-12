# LinkTracker

Telegram-бот для отслеживания обновлений по ссылкам на GitHub и Stack Overflow.

Система состоит из двух микросервисов - **Bot** и **Scrapper**, которые взаимодействуют по HTTP или gRPC.

![Bot](./.gitlab/bot.gif)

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
task docker:logs:services

```

Для запуска с agent'ом:

```bash

# 1) Собрать образы
task docker:build:kafka

# 2) Поднять Postgres + Bot + Scrapper(gRPC) + Agent
task docker:up:kafka:grpc

# 3) Смотреть логи
task docker:logs:services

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


## Телеметрия

### Запуск с телеметрией

```bash

# 1) Собрать образы
task docker:build:kafka

# 2) Поднять Postgres + Bot + Scrapper(gRPC) + Agent + telemetry
# Команда ниже является аналогом
# docker compose -f .\docker-compose.yaml -f .\docker-compose.kafka.yaml -f .\docker-compose.telemetry.yaml --profile kafka-grpc up -d --wait
task docker:up:kafka:grpc

# 3) Смотреть логи
task docker:logs:services

```

### Архитерктура

```mermaid
graph TD
    %% Стиль для компонентов
    classDef apps fill;
    classDef infra fill;
    classDef storage fill;
    classDef visual fill;

    subgraph Applications [Приложения]
        Bot[Telegram Bot]:::apps
        Scrapper[Scrapper Service]:::apps
    end

    subgraph TelemetryLayer [Сбор данных]
        OtelCol[OpenTelemetry Collector]:::infra
        MetricsEP["Endpoint: :8889/metrics <br> (Prometheus Exporter)"]:::infra
    end

    subgraph Monitoring [Мониторинг]
        Prom[Prometheus Server]:::storage
    end

    subgraph Visualization [Визуализация]
        Grafana[Grafana Dashboard]:::visual
    end

    Bot -- "Push OTLP (gRPC:4317)" --> OtelCol
    Scrapper -- "Push OTLP (gRPC:4317)" --> OtelCol
    
    OtelCol -.-> MetricsEP
    
    Prom -- "Pull / Scrape (HTTP:8889/metrics)" --> MetricsEP
    Grafana -- "PromQL Queries" --> Prom
```

Scrapper и Bot работают по push модели, и передают на OpenTelemetry Collector, который уже работает по pull модели и реализует endpoint /metrics. Сбор данных происходит в Prometheus, и визуализируется в Grafana.

### Scrapper telemetry

![Scrapper Telemetry](./.gitlab/grafana_scrapper.png)

#### Scrapper: RED — Rate (RPS по методам)
```promql
sum(rate(otel_api_requests_total{service_name="scrapper"}[5m])) by (method)
```
![Scrapper PromQL 1](./.gitlab/prom_q/scrapper_1.png)

#### Scrapper: RED — Error Rate (по статусам)
```promql
sum(rate(otel_api_requests_total{service_name="scrapper"}[5m])) by (status_code)
```
![Scrapper PromQL 2](./.gitlab/prom_q/scrapper_2.png)

#### Scrapper: Duration scrape — p50 / p95 / p99 по домену
```promql
histogram_quantile(0.50, sum(rate(otel_request_duration_ms_total_milliseconds_bucket{service_name="scrapper", scope="external_source"}[5m])) by (le, scope_type))
```
![Scrapper PromQL 3](./.gitlab/prom_q/scrapper_3.png)

#### Scrapper: Ссылки на мониторинге (по домену)
```promql
otel_links_on_track_total{service_name="scrapper"}
```
![Scrapper PromQL 4](./.gitlab/prom_q/scrapper_4.png)

#### Scrapper: Память (Heap / Stack)
```promql
otel_go_memory_used_bytes{service_name="scrapper", go_memory_type="other"}
otel_go_memory_used_bytes{service_name="scrapper", go_memory_type="stack"}
```
![Scrapper PromQL 5](./.gitlab/prom_q/scrapper_5.png)

#### Scrapper: Горутины
```promql
otel_go_goroutine_count{service_name="scrapper"}
```
![Scrapper PromQL 6](./.gitlab/prom_q/scrapper_6.png)

### Bot telemetry

![Agent Telemetry](./.gitlab/grafana_bot.png)

Bot: RED — Запросы к боту (по командам)
```promql
sum(rate(otel_command_requests_total{service_name="bot"}[5m])) by (command)
```
![Bot PromQL 1](./.gitlab/prom_q/bot_1.png)

Bot: Duration обработки команды — p50 / p95 / p99 по типу
```promql
histogram_quantile(0.50, sum(rate(otel_command_duration_ms_total_milliseconds_bucket{service_name="bot"}[5m])) by (le, scope_type))
```
![Bot PromQL 2](./.gitlab/prom_q/bot_2.png)

Bot: Отправленные нотификации
```promql
sum(otel_sent_notification_total{service_name="bot"}) by (service_name)
```
![Bot PromQL 3](./.gitlab/prom_q/bot_3.png)

Bot: Память (Heap / Stack)
```promql
otel_go_memory_used_bytes{service_name="bot", go_memory_type="other"}
otel_go_memory_used_bytes{service_name="bot", go_memory_type="stack"}
```
![Bot PromQL 4](./.gitlab/prom_q/bot_4.png)

Bot: Горутины
```promql
otel_go_goroutine_count{service_name="bot"}
```
![Bot PromQL 5](./.gitlab/prom_q/bot_5.png)

## Функциональные требования

| № | Описание |
|---|----------|
| FR-1 | Компоненты внешних систем для Scrapper-сервиса (БД, источники данных, LLM, Kafka) собирают метрики о количестве и длительности запросов |
| FR-2 | Компоненты пользовательского ввода для Bot-приложения собирают метрики о количестве и типе запросов (label - request_type) |
| FR-3 | Компоненты сетевого взаимодействия для Scrapper-сервиса собирают RED метрики |
| FR-4 | Scrapper-сервис имеет ручку /metrics для передачи метрик |
| FR-5 | Bot-приложение имеет выделенный порт и ручку /metrics на нем для передачи метрик (например, bot-service:8011/metrics) |

## Нефункциональные требования

| № | Описание |
|---|----------|
| NFR-1 | Метрики отдаются в формате Prometheus |
| NFR-2 | Метрики унифицированы для одинаковых случаев (например, поход во внешний источник) |
| NFR-3 | Дашборд в Grafana читаем, у каждой визуализации есть аннотация и понятное название |

## Критерии оценки

| Требование | Балл | Статус |
|-----------|------|--------|
| Собираются метрики из Scrapper-сервиса | 30 | 🟡 |
| Собираются метрики по Bot-приложению | 30 | 🟡 |
| Построен дашборд в Grafana и описаны PromQL запросы для визуализаций | 15 | 🟢 |
| Основных баллов | 55 | 🟡 |
| Метрики передаются приложениями по Push-модели через Prometheus Pushgateway | 5 | 🟢 |
| На метрику потребления RAM добавлен алерт через Grafana Alert | 5 | 🟢 |
| Кросс-ревью | 10 | — |
| Баллы за дополнительные критерии | 20 | — |
| Максимальное количество баллов | 75 | — |

*FR-4 и FR-5 - требования по отдаче метрик реализованы через агрегатор OpenTelemetry Collector. В нём присутствует endpoint /metrics, который возвращает метрики в формате Prometheus. Это гораздо удобнее для настройки телеметрии и не добавляет лишние порты в приложение*