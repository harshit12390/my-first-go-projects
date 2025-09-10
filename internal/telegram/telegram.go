package telegram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type BotConfig struct {
	BotToken string
	ChatID   string
}

type TelegramBot struct {
	bots []*botInstance
}

type botInstance struct {
	config  BotConfig
	baseURL string
}

func NewTelegramBot(configs []BotConfig) *TelegramBot {
	b := &TelegramBot{}
	for _, cfg := range configs {
		b.bots = append(b.bots, &botInstance{
			config:  cfg,
			baseURL: fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", cfg.BotToken),
		})
	}
	return b
}

func (b *TelegramBot) SendMessage(message, parseMode string) error {
	for _, bot := range b.bots {
		payload := map[string]interface{}{
			"chat_id":    bot.config.ChatID,
			"text":       message,
			"parse_mode": parseMode,
		}
		body, _ := json.Marshal(payload)
		_, err := http.Post(bot.baseURL, "application/json", bytes.NewBuffer(body))
		if err != nil {
			return err
		}
	}
	return nil
}
