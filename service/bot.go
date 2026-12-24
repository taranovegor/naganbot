package service

import (
	"encoding/json"
	"errors"
	"fmt"
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"image"
	_ "image/jpeg"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"time"
)

const parseMode = tgbotapi.ModeHTML

const (
	avatarTimeout  = 10 * time.Second
	avatarMaxBytes = 5 << 20
)

// ErrDeliveryUnknown means that the request failed, but Telegram may have accepted it.
var ErrDeliveryUnknown = errors.New("delivery outcome is unknown")

type Button struct {
	Data string
	Text string
}

type Keyboard [][]Button

func inlineKeyboardMarkup(keyboard Keyboard) tgbotapi.InlineKeyboardMarkup {
	var rows [][]tgbotapi.InlineKeyboardButton
	for _, row := range keyboard {
		var cols []tgbotapi.InlineKeyboardButton
		for _, button := range row {
			cols = append(cols, tgbotapi.NewInlineKeyboardButtonData(button.Text, button.Data))
		}
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(cols...))
	}

	return tgbotapi.NewInlineKeyboardMarkup(rows...)
}

type Bot struct {
	api *tgbotapi.BotAPI
}

func NewBot(
	api *tgbotapi.BotAPI,
) *Bot {
	return &Bot{
		api: api,
	}
}

func (bot Bot) SendMessage(chatID int64, text string) {
	_, err := bot.api.Send(tgbotapi.MessageConfig{
		BaseChat:              tgbotapi.BaseChat{ChatID: chatID},
		ParseMode:             parseMode,
		Text:                  text,
		DisableWebPagePreview: true,
	})
	if err != nil {
		log.Printf("failed to send message to chat %d: %v", chatID, err)
	}
}

// SendPictures sends 1 to 10 PNG pictures as one message. The caption belongs to the first picture.
// The error is ErrDeliveryUnknown if the chat may still have got the pictures.
func (bot Bot) SendPictures(chatID int64, caption string, pictures [][]byte) error {
	// Telegram does not accept an album with a single picture.
	if len(pictures) == 1 {
		photo := tgbotapi.NewPhoto(chatID, tgbotapi.FileBytes{Name: "1.png", Bytes: pictures[0]})
		photo.Caption = caption
		photo.ParseMode = parseMode
		_, err := bot.api.Send(photo)

		return markUnknownDelivery(err)
	}

	media := make([]interface{}, 0, len(pictures))
	for i, picture := range pictures {
		photo := tgbotapi.NewInputMediaPhoto(tgbotapi.FileBytes{Name: fmt.Sprintf("%d.png", i+1), Bytes: picture})
		if i == 0 {
			photo.Caption = caption
			photo.ParseMode = parseMode
		}
		media = append(media, photo)
	}

	_, err := bot.api.SendMediaGroup(tgbotapi.NewMediaGroup(chatID, media))

	return markUnknownDelivery(err)
}

// markUnknownDelivery wraps err in ErrDeliveryUnknown unless Telegram rejected the request or never got it.
func markUnknownDelivery(err error) error {
	if err == nil {
		return nil
	}

	var rejected *tgbotapi.Error
	var network *net.OpError
	if errors.As(err, &rejected) || errors.As(err, &network) && network.Op == "dial" {
		return err
	}

	return fmt.Errorf("%w: %w", ErrDeliveryUnknown, err)
}

// Avatar downloads the current profile photo of the user. It returns nil if the
// user has no photo, hides it, or the download fails.
func (bot Bot) Avatar(userID int64) image.Image {
	fileID, err := bot.avatarFileID(userID)
	if err != nil {
		log.Printf("failed to find avatar of user %d: %v", userID, err)
		return nil
	}
	if fileID == "" {
		return nil
	}

	avatar, err := bot.downloadImage(fileID)
	if err != nil {
		log.Printf("failed to download avatar of user %d: %v", userID, err)
		return nil
	}

	return avatar
}

// avatarFileID returns an empty string if the bot can see no photo.
func (bot Bot) avatarFileID(userID int64) (string, error) {
	photos, err := bot.api.GetUserProfilePhotos(tgbotapi.UserProfilePhotosConfig{UserID: userID, Limit: 1})
	if err != nil {
		return "", err
	}
	if len(photos.Photos) > 0 && len(photos.Photos[0]) > 0 {
		sizes := photos.Photos[0]
		return sizes[len(sizes)-1].FileID, nil
	}

	// Telegram can return an empty list for a user whose photo is still in the chat info.
	chat, err := bot.api.GetChat(tgbotapi.ChatInfoConfig{ChatConfig: tgbotapi.ChatConfig{ChatID: userID}})
	if err != nil {
		return "", err
	}
	if chat.Photo == nil {
		return "", nil
	}

	return chat.Photo.BigFileID, nil
}

func (bot Bot) downloadImage(fileID string) (image.Image, error) {
	link, err := bot.api.GetFileDirectURL(fileID)
	if err != nil {
		return nil, err
	}

	client := http.Client{Timeout: avatarTimeout}
	resp, err := client.Get(link)
	if err != nil {
		// The link contains the bot token, and url.Error prints the link.
		var urlErr *url.Error
		if errors.As(err, &urlErr) {
			err = urlErr.Err
		}
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", resp.Status)
	}

	picture, _, err := image.Decode(io.LimitReader(resp.Body, avatarMaxBytes))

	return picture, err
}

func (bot Bot) ReplyMessage(chatID int64, messageID int, text string) {
	_, err := bot.api.Send(tgbotapi.MessageConfig{
		BaseChat: tgbotapi.BaseChat{
			ChatID:           chatID,
			ReplyToMessageID: messageID,
		},
		ParseMode:             parseMode,
		Text:                  text,
		DisableWebPagePreview: true,
	})
	if err != nil {
		log.Printf("failed to reply to message %d in chat %d: %v", messageID, chatID, err)
	}
}

func (bot Bot) EditMessageText(chatID int64, messageID int, text string) {
	msg := tgbotapi.NewEditMessageText(chatID, messageID, text)
	msg.ParseMode = parseMode
	msg.DisableWebPagePreview = true
	_, err := bot.api.Request(msg)
	if err != nil {
		log.Printf("failed to edit message %d text in chat %d: %v", messageID, chatID, err)
	}
}

func (bot Bot) DeleteMessage(chatID int64, messageID int) {
	_, err := bot.api.Request(tgbotapi.NewDeleteMessage(chatID, messageID))
	if err != nil {
		log.Printf("failed to delete message %d in chat %d: %v", messageID, chatID, err)
	}
}

func (bot Bot) Ban(chatID int64, userID int64, untilDate int64) error {
	_, err := bot.api.Request(tgbotapi.BanChatMemberConfig{
		ChatMemberConfig: tgbotapi.ChatMemberConfig{
			ChatID: chatID,
			UserID: userID,
		},
		UntilDate: untilDate,
	})
	if err != nil {
		log.Printf("failed to ban user %d in chat %d: %v", userID, chatID, err)
	}

	return err
}

func (bot Bot) Kick(chatID int64, userID int64) error {
	return bot.Ban(chatID, userID, time.Now().Add(time.Minute).Unix())
}

func (bot Bot) SendInlineKeyboard(chatID int64, text string, keyboard Keyboard) {
	_, err := bot.api.Send(tgbotapi.MessageConfig{
		BaseChat: tgbotapi.BaseChat{
			ChatID:      chatID,
			ReplyMarkup: inlineKeyboardMarkup(keyboard),
		},
		ParseMode: parseMode,
		Text:      text,
	})
	if err != nil {
		log.Printf("failed to send inline keyboard to chat %d: %v", chatID, err)
	}
}

func (bot Bot) EditMessageReplyMarkup(chatID int64, messageID int, keyboard Keyboard) {
	_, err := bot.api.Request(tgbotapi.NewEditMessageReplyMarkup(chatID, messageID, inlineKeyboardMarkup(keyboard)))
	if err != nil {
		log.Printf("failed to edit message %d reply markup in chat %d: %v", messageID, chatID, err)
	}
}

func (bot Bot) AnswerCallback(callbackQueryID string, text string) {
	_, err := bot.api.Request(tgbotapi.NewCallback(callbackQueryID, text))
	if err != nil {
		log.Printf("failed to answer callback %s: %v", callbackQueryID, err)
	}
}

func (bot Bot) IsBot(chatID int64, userID int64) bool {
	member, err := bot.api.GetChatMember(tgbotapi.GetChatMemberConfig{
		ChatConfigWithUser: tgbotapi.ChatConfigWithUser{
			ChatID: chatID,
			UserID: userID,
		},
	})
	if err != nil {
		return false
	}
	return member.User.IsBot
}

func (bot Bot) IsChatMember(chatID int64, userID int64) bool {
	member, err := bot.api.GetChatMember(tgbotapi.GetChatMemberConfig{
		ChatConfigWithUser: tgbotapi.ChatConfigWithUser{
			ChatID: chatID,
			UserID: userID,
		},
	})
	if err != nil {
		return false
	}
	return !member.HasLeft() && !member.WasKicked()
}

func (bot Bot) IsAdmin(chatID int64, userID int64) (bool, error) {
	resp, err := bot.api.Request(tgbotapi.ChatAdministratorsConfig{
		ChatConfig: tgbotapi.ChatConfig{ChatID: chatID},
	})
	if err != nil {
		return false, err
	}

	var records []struct {
		User struct {
			ID int64 `json:"id"`
		} `json:"user"`
	}

	err = json.Unmarshal(resp.Result, &records)
	if err != nil {
		return false, err
	}

	for _, record := range records {
		if record.User.ID == userID {
			return true, nil
		}
	}

	return false, nil
}
