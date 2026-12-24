package service

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestAvatarFileID(t *testing.T) {
	const (
		noPhotos = `{"total_count":0,"photos":[]}`
		noPhoto  = `{"id":7,"type":"private"}`
	)

	for name, test := range map[string]struct {
		photos string
		chat   string
		want   string
	}{
		"largest profile photo": {`{"total_count":1,"photos":[[{"file_id":"small"},{"file_id":"large"}]]}`, noPhoto, "large"},
		"photo of the chat":     {noPhotos, `{"id":7,"type":"private","photo":{"small_file_id":"small","big_file_id":"big"}}`, "big"},
		"no photo":              {noPhotos, noPhoto, ""},
	} {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				result := `{"id":1,"is_bot":true}`
				switch {
				case strings.HasSuffix(r.URL.Path, "/getUserProfilePhotos"):
					result = test.photos
				case strings.HasSuffix(r.URL.Path, "/getChat"):
					result = test.chat
				}
				_, _ = w.Write([]byte(`{"ok":true,"result":` + result + `}`))
			}))
			defer server.Close()

			api, err := tgbotapi.NewBotAPIWithAPIEndpoint("token", server.URL+"/bot%s/%s")
			if err != nil {
				t.Fatalf("create api: %v", err)
			}
			if got, err := NewBot(api).avatarFileID(7); err != nil || got != test.want {
				t.Fatalf("expected %q, got %q, err %v", test.want, got, err)
			}
		})
	}
}
