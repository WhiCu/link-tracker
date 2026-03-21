#ЗАДАЧИ
Прокинуть глобальный Context
B scheduler добавить worker и clinetTimeout
Изменить defer env.cleanup() на t.Cleaner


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
| `/track <url>` | Начать отслеживание ссылки (с тегами) |
| `/untrack <url>` | Прекратить отслеживание |
| `/list` | Список отслеживаемых ссылок |
| `/help` | Справка по командам |
| `/cancel` | Отмена текущей операции |

**API:** `POST /updates` - приём уведомлений от Scrapper.

### Scrapper

Бэкенд-сервис: хранение ссылок, периодический опрос источников, отправка уведомлений в Bot.

**Поддерживаемые источники:**
- **GitHub** - активность репозитория (коммиты, PR, релизы)
- **Stack Overflow** - новые ответы на вопросы

**API:**

| Метод | Путь | Описание |
|-------|------|----------|
| `POST` | `/tg-chat/{id}` | Регистрация чата |
| `DELETE` | `/tg-chat/{id}` | Удаление чата |
| `GET` | `/links` | Получить ссылки  |
| `POST` | `/links` | Добавить ссылку |
| `DELETE` | `/links/{id}` | Удалить ссылку |

**Планировщик** проверяет ссылки каждые 30 секунд (настраивается в конфиге).

## Требования

- Go 1.25.1+
- Telegram Bot токен ([@BotFather](https://t.me/BotFather))
- [Task](https://taskfile.dev/)
## Конфигурация

Настройки - `config/config.yaml`. Секреты передаются через переменные окружения или `.env` файл:

```bash
export TELEGRAM_TOKEN=<токен>
export GITHUB_TOKEN=<токен>          # опционально
export STACKOVERFLOW_TOKEN=<токен>   # опционально
```

## Запуск

### Локально (Task)

```bash
# Сборка всех модулей
task build

# Запуск Bot и Scrapper по отдельности
task run:bot
task run:scrapper

# Запуск в gRPC-режиме
task run:bot:grpc
task run:scrapper:grpc
```

### Docker (HTTP)

```bash
task docker:build
task docker:up          # docker compose --profile http up -d
```

### Docker (gRPC)

```bash
task docker:build:grpc
task docker:up:grpc     # docker compose --profile grpc up -d
```

### Остановка контейнеров

```bash
task docker:down
```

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

### Функциональные требования

- [x] `/track` - диалоговый режим (машина состояний): бот запрашивает ссылку, затем теги; поддержка `/cancel` и отмена при вводе другой команды
- [x] `/untrack` - удаление ссылки из отслеживания
- [x] `/list` - вывод списка ссылок; фильтрация по тегу; сообщение при пустом списке
- [x] Неизвестные команды - уведомление пользователю
- [x] Повторное добавление ссылки - сообщение «Ссылка уже отслеживается»
- [x] Все endpoint'ы соответствуют OpenAPI-контракту
- [x] Базовый планировщик - уведомление при обнаружении изменений
- [x] Общение Bot <-> Scrapper по HTTP

### Нефункциональные требования

- [x] Фоновое отслеживание реализовано в отдельном сервисе Scrapper
- [x] Токен хранится в конфиге / переменной окружения
- [x] HTTP-клиенты GitHub и Stack Overflow написаны вручную (без SDK)
- [x] В тестах используются заглушки (mocks), без реальных вызовов к API
- [x] Типобезопасная конфигурация (Go-структуры с тегами `env` / `yaml` через `cleanenv`)
- [x] Структурное логирование (`slog` с key-value)

### Бонусные требования

- [ ] Интеграционные тесты с Testcontainers (end-to-end через HTTP)
- [x] Поддержка gRPC между Bot и Scrapper

## Критерии оценки

| Критерий | Баллы | Статус |
|----------|-------|--------|
| FR 1.1 - `/track`: диалог, ссылка, теги, фильтры | 15 | ✅ |
| FR 1.2 - `/untrack`: удаление ссылки | 15 | ✅ |
| FR 1.3 - `/list`: список ссылок или «нет ссылок» | 15 | ✅ |
| NFR - Scrapper отслеживает ссылки, запросы по HTTP | 30 | ✅ |
| NFR - Scrapper уведомляет бот по REST API | 15 | ✅ |
| Написаны тесты к сервисам | 10 | ✅ |
| BR - тесты в Testcontainers | 10 | ❎ |
| BR - REST → gRPC | 20 | ✅ |
| **Итого** | **130** | |
