package service

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// TelegramClient sends HTTP requests to Telegram. Its errors leave out the URL, because the URL contains the bot token.
type TelegramClient struct {
	http http.Client
}

var _ tgbotapi.HTTPClient = (*TelegramClient)(nil)

func NewTelegramClient(timeout time.Duration) *TelegramClient {
	return &TelegramClient{http: http.Client{Timeout: timeout}}
}

func (c *TelegramClient) Do(req *http.Request) (*http.Response, error) {
	resp, err := c.http.Do(req)

	return resp, withoutURL(err)
}

func withoutURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}

	return err
}
