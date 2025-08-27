.PHONY: build run clean docker-build docker-run setup test

# Имя бинарного файла
BINARY_NAME=antiinsult-bot

# Сборка проекта
build:
	go build -o $(BINARY_NAME) ./cmd/app

# Запуск с автоматической сборкой
run:
	go run ./cmd/app

# Установка зависимостей
deps:
	go mod tidy
	go mod download

# Очистка сборочных файлов
clean:
	go clean
	rm -f $(BINARY_NAME)

# Настройка проекта (копирование примера конфига)
setup:
	@if [ ! -f config.json ]; then \
		cp config.json.example config.json; \
		echo "Скопирован config.json.example -> config.json"; \
		echo "Не забудьте указать ваш токен бота в config.json или установить переменную TELEGRAM_BOT_TOKEN"; \
	else \
		echo "config.json уже существует"; \
	fi

# Сборка Docker образа
docker-build:
	docker build -t antiinsult-bot .

# Запуск в Docker (требует переменную TELEGRAM_BOT_TOKEN)
docker-run:
	docker run --rm -e TELEGRAM_BOT_TOKEN=$(TELEGRAM_BOT_TOKEN) antiinsult-bot

# Форматирование кода
fmt:
	go fmt ./...

# Проверка кода
vet:
	go vet ./...

# Сборка для разных платформ
build-all:
	GOOS=linux GOARCH=amd64 go build -o $(BINARY_NAME)-linux-amd64 .
	GOOS=windows GOARCH=amd64 go build -o $(BINARY_NAME)-windows-amd64.exe .
	GOOS=darwin GOARCH=amd64 go build -o $(BINARY_NAME)-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build -o $(BINARY_NAME)-darwin-arm64 .

# Помощь
help:
	@echo "Доступные команды:"
	@echo "  build        - Собрать проект"
	@echo "  run          - Запустить проект"
	@echo "  deps         - Установить зависимости"
	@echo "  clean        - Очистить сборочные файлы"
	@echo "  setup        - Настроить проект (создать config.json)"
	@echo "  docker-build - Собрать Docker образ"
	@echo "  docker-run   - Запустить в Docker"
	@echo "  fmt          - Форматировать код"
	@echo "  vet          - Проверить код"
	@echo "  build-all    - Собрать для всех платформ"
	@echo "  help         - Показать эту справку" 