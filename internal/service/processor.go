package service

import (
	"strings"

	"go-tg-antiinsult-bot/pkg/logger"
)

type Processor struct {
	log     logger.Logger
	service *Service
}

func NewProcessor(log logger.Logger, service *Service) *Processor {
	return &Processor{log: log, service: service}
}

func (p *Processor) Process(username, text string) {
	text = strings.TrimSpace(text)

	switch {
	case strings.HasPrefix(text, "/start"):
		p.service.SendMessage(username, "Привет 👋 Я бот на Go!")
	case strings.HasPrefix(text, "/help"):
		p.service.SendMessage(username, "Доступные команды: /start, /help, /echo <текст>")
	case strings.HasPrefix(text, "/echo"):
		msg := strings.TrimPrefix(text, "/echo")
		p.service.SendMessage(username, "Эхо: "+strings.TrimSpace(msg))
	default:
		p.service.SendMessage(username, "Неизвестная команда ❓ Попробуй /help")
	}
}
