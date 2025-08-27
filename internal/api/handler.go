package http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"go-tg-antiinsult-bot/internal/config"
	"go-tg-antiinsult-bot/internal/service"
	"go-tg-antiinsult-bot/pkg/logger"
)

type Update struct {
	Message struct {
		MessageID int    `json:"message_id"`
		Text      string `json:"text"`
		Date      int64  `json:"date"`
		From      struct {
			ID        int    `json:"id"`
			IsBot     bool   `json:"is_bot"`
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name,omitempty"`
			Username  string `json:"username,omitempty"`
		} `json:"from"`
		Chat struct {
			ID    int64  `json:"id"`
			Type  string `json:"type"`
			Title string `json:"title,omitempty"`
		} `json:"chat"`
	} `json:"message"`
}

type Handler struct {
	log           logger.Logger
	processor     *service.Processor
	cfg           *config.Config
	badWordsRegex *regexp.Regexp
}

func NewHandler(log logger.Logger, processor *service.Processor, cfg *config.Config) *Handler {
	var badWordsRegex *regexp.Regexp

	// Компилируем регулярное выражение для проверки матерных слов
	if cfg.Rules.BadWordsRegex != "" {
		var err error
		badWordsRegex, err = regexp.Compile("(?i)" + cfg.Rules.BadWordsRegex)
		if err != nil {
			log.Errorf("Failed to compile bad words regex: %v", err)
			log.Infof("Bad words filtering will be disabled")
			badWordsRegex = nil
		} else {
			log.Infof("Bad words regex compiled successfully")
		}
	} else {
		log.Infof("No bad words regex configured")
	}

	return &Handler{
		log:           log,
		processor:     processor,
		cfg:           cfg,
		badWordsRegex: badWordsRegex,
	}
}

// containsBadWords проверяет содержит ли текст матерные слова
func (h *Handler) containsBadWords(text string) bool {
	if text == "" || h.badWordsRegex == nil {
		return false
	}
	return h.badWordsRegex.MatchString(text)
}

func (h *Handler) WebhookHandler(w http.ResponseWriter, r *http.Request) {
	var update Update
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		h.log.Errorf("Failed to decode webhook payload: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Проверяем что сообщение из указанной группы
	if h.cfg.Telegram.GroupID != "" {
		targetGroupID, err := strconv.ParseInt(h.cfg.Telegram.GroupID, 10, 64)
		if err != nil {
			h.log.Errorf("Invalid TELEGRAM_GROUP_ID format: %v", err)
			w.WriteHeader(http.StatusOK)
			return
		}

		if update.Message.Chat.Type == "group" || update.Message.Chat.Type == "supergroup" {
			if update.Message.Chat.ID != targetGroupID {
				h.log.Infof("Message from different chat [%d], ignoring (target group: %d)",
					update.Message.Chat.ID, targetGroupID)
				w.WriteHeader(http.StatusOK)
				return
			}
		}
	}

	// Расширенное логирование сообщения
	msgTime := time.Unix(update.Message.Date, 0)
	userName := update.Message.From.Username
	if userName == "" {
		userName = fmt.Sprintf("%s %s", update.Message.From.FirstName, update.Message.From.LastName)
	}

	h.log.Infof(
		"Message received: [ID:%d] [Chat:%d:%s] [User:%d:%s] [Time:%s] [Text:%s]",
		update.Message.MessageID,
		update.Message.Chat.ID,
		update.Message.Chat.Type,
		update.Message.From.ID,
		userName,
		msgTime.Format("2006-01-02 15:04:05"),
		update.Message.Text,
	)

	// Проверяем на матерные слова
	if h.containsBadWords(update.Message.Text) {
		h.log.Errorf(
			"⚠️ BAD WORDS DETECTED: [ID:%d] [User:%d:%s] [Text:%s]",
			update.Message.MessageID,
			update.Message.From.ID,
			userName,
			update.Message.Text,
		)

		// TODO: здесь можно добавить логику удаления сообщения или отправки предупреждения
	}

	// Обрабатываем только если это не бот
	if !update.Message.From.IsBot {
		h.processor.Process(update.Message.From.Username, update.Message.Text)
	}

	w.WriteHeader(http.StatusOK)
}
