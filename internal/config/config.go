package config

import (
	"log"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Rules    Rules
	Telegram Telegram
	Server   HttpServer
}

type HttpServer struct {
	Host string `env:"SERVER_HOST" env-default:"" env-description:"tcp network address"`
	Port int    `env:"SERVER_PORT" env-default:"80" env-description:"server port"`
}

type Telegram struct {
	BotToken   string `env:"TELEGRAM_BOT_TOKEN" env-default:"" env-description:"Telegram bot token"`
	GroupID    string `env:"TELEGRAM_GROUP_ID" env-default:"" env-description:"Telegram group ID"`
	WebhookURL string `env:"TELEGRAM_WEBHOOK_URL" env-default:"" env-description:"Telegram webhook URL"`
}

type Rules struct {
	BadWordsRegex string `env:"BAD_WORDS_REGEX" env-default:"" env-description:"Bad words regex"`
	WarningText   string `env:"WARNING_TEXT" env-default:"" env-description:"Warning text"`
}

func MustLoad() *Config {
	cfg := Config{}

	// Загружаем .env файл, если он существует
	if err := cleanenv.ReadConfig(".env", &cfg); err != nil {
		// Если .env файл не найден, пробуем читать из переменных окружения
		if err := cleanenv.ReadEnv(&cfg); err != nil {
			log.Fatalf("failed to read config: %v", err)
		}
	}
	return &cfg
}
