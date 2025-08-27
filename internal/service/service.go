package service

import (
	"fmt"

	"go-tg-antiinsult-bot/pkg/logger"
)

type Service struct {
	log logger.Logger
}

func NewService(log logger.Logger) *Service {
	return &Service{log: log}
}

func (s *Service) SendMessage(username, text string) {
	// Здесь должен быть вызов внешнего API (например Telegram)
	s.log.Infof("Send message to %s: %s", username, text)
	fmt.Printf("➡️  Message to %s: %s\n", username, text)
}
