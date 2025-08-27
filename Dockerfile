FROM golang:1.21-alpine AS builder

# Устанавливаем рабочую директорию
WORKDIR /app

# Копируем go.mod и go.sum
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN go build -o antiinsult-bot .

# Финальный образ
FROM alpine:latest

# Устанавливаем ca-certificates для HTTPS
RUN apk --no-cache add ca-certificates

# Создаем рабочую директорию
WORKDIR /root/

# Копируем бинарный файл из builder
COPY --from=builder /app/antiinsult-bot .

# Копируем пример конфигурации
COPY --from=builder /app/config.json.example .

# Запускаем бота
CMD ["./antiinsult-bot"] 