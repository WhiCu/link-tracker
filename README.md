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
  domain/               - доменные модели (Link, LinkUpdate)
  infrastructure/       - конфигурация, логирование, хранилище
api/                    - OpenAPI-спецификации, proto-файлы, сгенерированный код
pkg/client/             - клиенты GitHub и Stack Overflow
config/                 - конфигурационные файлы
```

## Выполненные требования

### Настройка Kafka

#### Настройка KRaft

- KAFKA_PROCESS_ROLES: 'broker,controller' - каждый узел и хранит информацию, и может быть контроллером
- KAFKA_CONTROLLER_QUORUM_VOTERS: '1@kafka-1:9093,2@kafka-2:9093,3@kafka-3:9093' - список всех узлов, которые участвуют в KRaft
- CLUSTER_ID: 'MkU3OEVBNTcwNTJENDM2Qk' - идентификатор кластера (выбран случайно, может быть любой)

#### Настройка сети

- KAFKA_LISTENER_SECURITY_PROTOCOL_MAP: 'CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT,PLAINTEXT_HOST:PLAINTEXT' - все типы узла идут без шифрования
- KAFKA_CONTROLLER_LISTENER_NAMES: 'CONTROLLER' - какой именно тип используется для служебного трафика (для настройки KRaft)
- KAFKA_INTER_BROKER_LISTENER_NAME: 'PLAINTEXT' - какой именно тип используется для внутреннего трафика (для обмена сообщениями)
- KAFKA_LISTENERS: 'PLAINTEXT://:29092,CONTROLLER://:9093,PLAINTEXT_HOST://:9092' - на каких типах соединений узел будет слушать
- KAFKA_ADVERTISED_LISTENERS: 'PLAINTEXT://kafka-2:29092,PLAINTEXT_HOST://localhost:9093' - адресса, которые узел сообщает другим узлам или клиентам

#### Настройки репликации и надежности

- KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 3 - задаёт кол-во реплик для топика offsets 
- KAFKA_DEFAULT_REPLICATION_FACTOR: 3 - кол-во реплик по умолчанию для всех топиков
- KAFKA_MIN_INSYNC_REPLICAS: 2 - минимальное кол-во реплик, которые должны получить копию сообщения, включаю получившуюю сообщение изначально

#### Настройки хранения и управления данными

- KAFKA_AUTO_CREATE_TOPICS_ENABLE: "false" - отключает автоматическое создание топиков
- KAFKA_LOG_RETENTION_HOURS: 24 - Время хранения сообщений в топиках

#### Настройки Samara

-	cfg.Version = sarama.V3_6_0_0 - указывает версию Kafka
-	cfg.Producer.RequiredAcks = sarama.WaitForAll - scrapper не будет считать сообщение отправленным, пока 2 реплики не подтвердят запись
-	cfg.Producer.Retry.Max = 5 - максимальное кол-во попыток отправить сообщение в Kafka при ошибке сети 
-	cfg.Producer.Return.Successes = true - включает канал Successes, куда поступают метаданные об успешно отправленных сообщениях
-	cfg.Producer.Return.Errors = true - включает канал Errors, куда поступают метаданные об ошибках при отправке сообщений
-	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest - начинает чтение с самого старого доступного незакоммиченного сообщения
-	cfg.Consumer.Offsets.AutoCommit.Enable = false - авто-коммит смещений выключен

Клиент будет повторять запросы метаданных до 15 попыток с паузой 500 мс
-	cfg.Metadata.Retry.Max = 15
-	cfg.Metadata.Retry.Backoff = 500 * time.Millisecond 

Клиент будет повторять запросы об изменениях конфигурации топиков или брокеров до 15 попыток с паузой 500 мс
-	cfg.Admin.Retry.Max = 15 
-	cfg.Admin.Retry.Backoff = 500 * time.Millisecond

#### Итог

В итоге данных настроек должен получится тип доставки At-least-once

Так как пользователю бота важно получить уведомление хотя-бы раз

### Основное задание

- [x] Добавьте возможность асинхронной отправки нотификаций из Scraper в Bot посредством использования очереди сообщений Apache Kafka
- [x] Дополните ваш docker-compose, добавив в него отказоустойчивый кластер Apache Kafka состоящий из трех брокеров и Kraft'а в качестве координатора
- [x] Добавьте в кластер топик для отправки нотификаций (либо программно, либо с помощью скрипта). Поясните, почему выбрали те или иные настройки для вашего топика
- [x] Покройте новый функционал тестами, в том числе и с поднятием Apache Kafka с помощью Testcontainers (В качестве более легкого варианта, используется redpanda)


### Дополнительные задания

- [x] Добавьте в консьюмер повторную обработку сообщений в случае возникновения ошибок.
- [x] Реализуйте отправку сообщений согласно паттерну Transactional Outbox.
- [x] Используйте Avro-схему для описания формата сообщений, передаваемых между сервисами, а также для сериализации и десериализации данных при передаче их через Kafka

## Критерии оценки (по этому заданию)

| № | Требование | Баллы | Статус |
|---|------------|-------|--------|
| 1 | Асинхронная отправки нотификаций из Scraper в Bot | 80 | ✅  |
| 2 | Кластер Apache Kafka | 5 | ✅  |
| 2 | Добавление в кластер топика | 5 | ✅  |
| 2 | Покрытие тестами | 10 | ✅  |
|  | **Основных баллов** | **100** | **Выполнено** |
| 1 | Повторная обработка сообщений | 10 | ✅  |
| 2 | Transactional Outbox | 30 | ✅  |
| 3 | Schema Registry | 20 | ✅  |
|  | **Бонусных баллов** | **60** | **Выполнено** |
