package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	api "go-tg-antiinsult-bot/internal/api"
	"go-tg-antiinsult-bot/internal/config"
	"go-tg-antiinsult-bot/internal/server"
	"go-tg-antiinsult-bot/internal/service"
	"go-tg-antiinsult-bot/pkg/logger"
)

var (
	cfg *config.Config
)

type WebhookRequest struct {
	URL string `json:"url"`
}

func main() {
	// Загружаем конфигурацию
	cfg = config.MustLoad()

	if cfg.Telegram.BotToken == "" {
		log.Fatal("Токен бота не задан. Укажите TELEGRAM_BOT_TOKEN в переменной окружения или в config.json")
	}

	// Логгер
	logger := logger.New()

	// Устанавливаем webhook если URL указан
	if cfg.Telegram.WebhookURL != "" {
		if err := setWebhook(cfg.Telegram.BotToken, cfg.Telegram.WebhookURL); err != nil {
			logger.Errorf("failed to set webhook: %v", err)
		} else {
			logger.Infof("webhook set successfully: %s", cfg.Telegram.WebhookURL)
		}
	}

	// Инициализация слоёв
	svc := service.NewService(logger)
	processor := service.NewProcessor(logger, svc)
	handler := api.NewHandler(logger, processor, cfg)

	// Роутер через chi
	router := api.NewRouter(logger, handler)

	// HTTP сервер
	httpServer := server.NewServer(logger, cfg, router)

	// Канал для graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)

	go func() {
		if err := httpServer.Run(); err != nil {
			logger.Errorf("server error: %v", err)
		}
	}()

	<-stop
	logger.Infof("got stop signal, shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Errorf("shutdown error: %v", err)
	}
}

// setWebhook устанавливает webhook для Telegram бота
func setWebhook(botToken, webhookURL string) error {
	url := fmt.Sprintf("https://api.telegram.org/bot%s/setWebhook", botToken)

	payload := WebhookRequest{
		URL: webhookURL,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram API returned status: %d", resp.StatusCode)
	}

	return nil
}

// 	// Создаем бота
// 	var err error
// 	bot, err = tgbotapi.NewBotAPI(cfg.Telegram.BotToken)
// 	if err != nil {
// 		log.Fatal("Ошибка создания бота:", err)
// 	}

// 	log.Printf("Бот запущен: %s", bot.Self.UserName)

// 	// Компилируем регулярное выражение для фильтрации
// 	if cfg.Rules.BadWordsRegex != "" {
// 		var err error
// 		// Улучшенное регулярное выражение, совместимое с Go RE2
// 		badWordsRegex, err = regexp.Compile("(?i)" + cfg.Rules.BadWordsRegex)
// 		if err != nil {
// 			log.Printf("Ошибка компиляции регулярного выражения: %v", err)
// 			log.Println("Используется упрощенное регулярное выражение")
// 			// Fallback к упрощенному регулярному выражению
// 			badWordsRegex, err = regexp.Compile(`(?i)[а-яё]*(хуй|хер|хрен|блядь|бля|ебать|ебан|пизд|говно|дерьм|сука|мудак|засран|срань)[а-яё]*`)
// 			if err != nil {
// 				log.Fatal("Ошибка компиляции упрощенного регулярного выражения:", err)
// 			}
// 		}
// 	} else {
// 		log.Println("Регулярное выражение не задано, бот не будет фильтровать сообщения")
// 	}

// 	// Настраиваем получение обновлений
// 	u := tgbotapi.NewUpdate(0)
// 	u.Timeout = 60

// 	updates := bot.GetUpdatesChan(u)

// 	// Обрабатываем сообщения
// 	for update := range updates {
// 		if update.Message != nil {
// 			handleMessage(update.Message)
// 		}
// 	}
// }

// func handleMessage(message *tgbotapi.Message) {
// 	// Проверяем только сообщения в группах и супергруппах
// 	if message.Chat.Type != "group" && message.Chat.Type != "supergroup" {
// 		return
// 	}

// 	// Проверяем текст сообщения на наличие матерных слов
// 	if containsBadWords(message.Text) {
// 		// Удаляем сообщение
// 		deleteMsg := tgbotapi.NewDeleteMessage(message.Chat.ID, message.MessageID)
// 		if _, err := bot.Request(deleteMsg); err != nil {
// 			log.Printf("Ошибка удаления сообщения: %v", err)
// 		}

// 		// Отправляем предупреждение с тэгом пользователя
// 		warning := formatWarningMessage(message)
// 		msg := tgbotapi.NewMessage(message.Chat.ID, warning)
// 		msg.ParseMode = "Markdown"

// 		if _, err := bot.Send(msg); err != nil {
// 			log.Printf("Ошибка отправки предупреждения: %v", err)
// 		}

// 		log.Printf("Удалено сообщение с матом от пользователя %s в чате %d",
// 			getUserName(message.From), message.Chat.ID)
// 	}
// }

// func containsBadWords(text string) bool {
// 	if text == "" || badWordsRegex == nil {
// 		return false
// 	}

// 	// Проверяем текст на соответствие регулярному выражению
// 	return badWordsRegex.MatchString(text)
// }

// func formatWarningMessage(message *tgbotapi.Message) string {
// 	userName := getUserName(message.From)

// 	// Используем шаблон из конфигурации
// 	if strings.Contains(cfg.Rules.WarningText, "%s") {
// 		return strings.Replace(cfg.Rules.WarningText, "%s", userName, 1)
// 	}

// 	// Если шаблон не содержит %s, просто добавляем имя пользователя в начало
// 	return userName + ", " + cfg.Rules.WarningText
// }

// func getUserName(user *tgbotapi.User) string {
// 	if user.UserName != "" {
// 		return "@" + user.UserName
// 	}

// 	name := user.FirstName
// 	if user.LastName != "" {
// 		name += " " + user.LastName
// 	}

// 	if name == "" {
// 		return "Пользователь"
// 	}

// 	return name
// }
