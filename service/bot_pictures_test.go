package service

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestSendPicturesReportsUnknownDelivery(t *testing.T) {
	rejection := func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"ok":false,"error_code":400,"description":"no rights"}`))
	}
	lostAnswer := func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }

	for name, test := range map[string]struct {
		answer      http.HandlerFunc
		stopServer  bool
		wantUnknown bool
	}{
		"rejected":      {rejection, false, false},
		"not connected": {rejection, true, false},
		"lost answer":   {lostAnswer, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			answer := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
			})
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { answer(w, r) }))
			defer server.Close()
			api, err := tgbotapi.NewBotAPIWithClient("token", server.URL+"/bot%s/%s", NewTelegramClient(time.Second))
			if err != nil {
				t.Fatalf("create api: %v", err)
			}
			answer = test.answer
			if test.stopServer {
				server.Close()
			}

			for _, pictures := range [][][]byte{{{1}}, {{1}, {2}}} {
				err := NewBot(api).SendPictures(1, "caption", pictures)
				if err == nil || errors.Is(err, ErrDeliveryUnknown) != test.wantUnknown {
					t.Fatalf("%d pictures: expected unknown delivery %t, got %v", len(pictures), test.wantUnknown, err)
				}
			}
		})
	}
}
