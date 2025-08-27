# Go Telegram Anti-Insult Bot

Современный Telegram-бот для модерации ненормативной лексики в группах с архитектурой на базе HTTP webhook'ов. Автоматически обнаруживает и логирует сообщения с матерными словами.

## 🚀 Возможности

- 🔍 **Умная фильтрация мата** - настраиваемые регулярные выражения для обнаружения ненормативной лексики
- 📝 **Детальное логирование** - полная информация о каждом сообщении (ID, время, пользователь, чат)
- 🎯 **Фокус на группе** - мониторинг только указанной группы
- 🔗 **Webhook архитектура** - современный подход вместо polling
- ⚡ **HTTP сервер** - на базе chi router с middleware
- 🛡️ **Безопасность** - фильтрация ботов и валидация запросов

## 📋 Требования

- Go 1.21 или выше
- Токен Telegram-бота (получить у [@BotFather](https://t.me/botfather))
- Внешний URL для webhook'ов (ngrok для разработки)

## 🛠 Установка и настройка

### 1. Клонирование репозитория

```bash
git clone <repository-url>
cd Go-TG-AntiInsult-Bot
```

### 2. Установка зависимостей

```bash
go mod tidy
```

### 3. Создание бота в Telegram

1. Напишите [@BotFather](https://t.me/botfather) в Telegram
2. Выполните команду `/newbot`
3. Следуйте инструкциям и получите токен бота
4. Сохраните токен - он понадобится для настройки

### 4. Настройка конфигурации

Создайте файл `.env` в корне проекта:

```bash
cp .env.example .env
```

Добавьте файл `.env` в корень проекта и укажите ваши параметры:

```env
# Сервер
SERVER_HOST=localhost
SERVER_PORT=8080

# Telegram
TELEGRAM_BOT_TOKEN=your_bot_token_here
TELEGRAM_GROUP_ID=-1001234567890
TELEGRAM_WEBHOOK_URL=https://your-domain.com

# Фильтрация
BAD_WORDS_REGEX=(ху([яйиеёю])|бл([эя]|еа?)([дт][ьъ]?)?|п[иеё]зд|[её]б|сука|манд|мудак|засран|срань|говно|дерьм)
WARNING_TEXT=⚠️ %s, ваше сообщение было удалено за использование ненормативной лексики. Пожалуйста, соблюдайте правила общения в группе.
```

### 5. Получение ID группы

Для получения ID группы:

1. Добавьте бота [@userinfobot](https://t.me/userinfobot) в вашу группу
2. Напишите любое сообщение в группе
3. Бот покажет ID группы (например: `-1001234567890`)
4. Укажите этот ID в `TELEGRAM_GROUP_ID`

### 6. Настройка webhook (для разработки)

Для разработки используйте ngrok:

```bash
# Установите ngrok
brew install ngrok  # macOS
# или скачайте с https://ngrok.com/

# Запустите туннель
ngrok http 8080

# Скопируйте HTTPS URL (например: https://abc123.ngrok-free.app)
# Укажите этот URL в TELEGRAM_WEBHOOK_URL
```

## 🏃‍♂️ Запуск

```bash
go run cmd/app/main.go
```

Или скомпилируйте и запустите:

```bash
go build -o antiinsult-bot cmd/app/main.go
./antiinsult-bot
```

### Пример успешного запуска:

```
2025/01/26 22:00:00 [INFO] Bad words regex compiled successfully
2025/01/26 22:00:00 [INFO] webhook set successfully: https://abc123.ngrok-free.app
2025/01/26 22:00:00 [INFO] starting server on localhost:8080
```

## 📊 Логирование

Бот детально логирует все сообщения из указанной группы:

### Обычное сообщение:

```
[INFO] Message received: [ID:123] [Chat:-1001234567890:supergroup] [User:123456789:@username] [Time:2025-01-26 22:00:00] [Text:Привет всем!]
```

### Сообщение с матом:

```
[INFO] Message received: [ID:124] [Chat:-1001234567890:supergroup] [User:123456789:@username] [Time:2025-01-26 22:01:00] [Text:плохое слово]
[ERROR] ⚠️ BAD WORDS DETECTED: [ID:124] [User:123456789:@username] [Text:плохое слово]
```

## ⚙️ Конфигурация

### Переменные окружения

| Параметр               | Описание                      | Пример                  |
| ---------------------- | ----------------------------- | ----------------------- |
| `SERVER_HOST`          | Хост сервера                  | `localhost`             |
| `SERVER_PORT`          | Порт сервера                  | `8080`                  |
| `TELEGRAM_BOT_TOKEN`   | Токен бота                    | `123456:ABC-DEF...`     |
| `TELEGRAM_GROUP_ID`    | ID целевой группы             | `-1001234567890`        |
| `TELEGRAM_WEBHOOK_URL` | URL для webhook'ов            | `https://domain.com`    |
| `BAD_WORDS_REGEX`      | Регулярное выражение для мата | `(плохо\|слово)`        |
| `WARNING_TEXT`         | Шаблон предупреждения         | `⚠️ %s, предупреждение` |

### Регулярные выражения

Система поддерживает сложные регулярные выражения для фильтрации:

```regex
# Пример: различные вариации матерных слов
(ху([яйиеёю])|бл([эя]|еа?)([дт][ьъ]?)?|п[иеё]зд|[её]б|сука|манд|мудак|засран|срань|говно|дерьм)
```

## 🏗 Архитектура

```
cmd/app/main.go          # Точка входа
├── internal/
│   ├── api/
│   │   ├── handler.go   # HTTP обработчики
│   │   └── router.go    # Chi роутер
│   ├── config/
│   │   └── config.go    # Конфигурация
│   ├── server/
│   │   └── server.go    # HTTP сервер
│   └── service/
│       ├── processor.go # Обработка сообщений
│       └── service.go   # Бизнес-логика
└── pkg/
    └── logger/
        ├── logger.go    # Логгер
        └── middleware.go # HTTP middleware
```

## 🐳 Развертывание

### Docker

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o antiinsult-bot cmd/app/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

COPY --from=builder /app/antiinsult-bot .

CMD ["./antiinsult-bot"]
```

```bash
docker build -t antiinsult-bot .
docker run -d --env-file .env -p 8080:8080 antiinsult-bot
```

### Systemd (Linux)

Создайте файл `/etc/systemd/system/antiinsult-bot.service`:

```ini
[Unit]
Description=Telegram Anti-Insult Bot
After=network.target

[Service]
Type=simple
User=your-user
WorkingDirectory=/path/to/Go-TG-AntiInsult-Bot
ExecStart=/path/to/Go-TG-AntiInsult-Bot/antiinsult-bot
EnvironmentFile=/path/to/.env
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable antiinsult-bot
sudo systemctl start antiinsult-bot
```

## 🔧 Разработка

### Структура проекта

- **Clean Architecture** - разделение на слои
- **Chi Router** - HTTP роутер с middleware
- **Structured Logging** - детальные логи
- **Environment Configuration** - .env файлы

### Добавление новых функций

1. Обработчики HTTP → `internal/api/handler.go`
2. Бизнес-логика → `internal/service/`
3. Конфигурация → `internal/config/config.go`

## 🤝 Вклад в проект

1. Fork репозитория
2. Создайте feature branch
3. Сделайте изменения
4. Добавьте тесты
5. Создайте Pull Request

## 📄 Лицензия

MIT License

## 🆘 Поддержка

Если у вас есть вопросы или предложения, создайте issue в репозитории.

---

**Примечание**: Для продакшена рекомендуется использовать HTTPS и настроить соответствующие права доступа для файла .env.
