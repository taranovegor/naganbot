package service

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestTelegramClientKeepsTheTokenOutOfErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	api, err := tgbotapi.NewBotAPIWithClient("secret-token", server.URL+"/bot%s/%s", NewTelegramClient(time.Second))
	if err != nil {
		t.Fatalf("create api: %v", err)
	}
	server.Close()

	var buf bytes.Buffer
	original := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(original) })

	bot := NewBot(api)
	bot.SendMessage(1, "hello")
	bot.Avatar(7)
	sendErr := bot.SendPictures(1, "caption", [][]byte{{1}, {2}})
	if sendErr == nil {
		t.Fatal("expected the sending to fail")
	}

	output := buf.String() + sendErr.Error()
	if strings.Count(output, "connection refused") != 3 {
		t.Fatalf("expected three connection errors, got %q", output)
	}
	if strings.Contains(output, "secret-token") {
		t.Fatalf("expected no token in the errors, got %q", output)
	}
}
