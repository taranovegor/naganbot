package usecase

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/taranovegor/naganbot/domain"
	"github.com/taranovegor/naganbot/service"
	"github.com/taranovegor/naganbot/translator"
)

// recapClaimLifetime is longer than the slowest sending. An unfinished claim older than
// this was left by a bot that stopped halfway.
const recapClaimLifetime = 6 * time.Hour

type recapPainter interface {
	Paint(chatTitle string, recap domain.YearRecap) ([][]byte, error)
}

type pictureSender interface {
	SendPictures(chatID int64, caption string, pictures [][]byte) error
}

// SendYearRecapUseCase sends each chat at most one recap of a year.
type SendYearRecapUseCase struct {
	recapRepo domain.YearRecapRepository
	chatRepo  domain.ChatRepository
	painter   recapPainter
	sender    pictureSender
	trans     *translator.Translator
}

func NewSendYearRecapUseCase(
	recapRepo domain.YearRecapRepository,
	chatRepo domain.ChatRepository,
	painter recapPainter,
	sender pictureSender,
	trans *translator.Translator,
) *SendYearRecapUseCase {
	return &SendYearRecapUseCase{
		recapRepo: recapRepo,
		chatRepo:  chatRepo,
		painter:   painter,
		sender:    sender,
		trans:     trans,
	}
}

// AfterGame sends the recap of the year that ends today, or else of the previous year, if it is
// not claimed yet. The previous year is due in January, and later only if a game of that year
// was played within the last month.
// After an error the next call tries again, unless the chat may already have the recap.
func (uc *SendYearRecapUseCase) AfterGame(chatID int64, now time.Time) error {
	// A chat plays at most one game a day, so a game on 31 December is the last one of the year.
	if now.Month() == time.December && now.Day() == 31 {
		return uc.sendOnce(chatID, now.Year(), now)
	}

	year := now.Year() - 1
	if now.Month() != time.January {
		from, to := yearRange(year, now.Location())
		// Without the limit, a chat that never got its recap would get it many months later.
		late, err := uc.recapRepo.HasLateGame(chatID, from, to, now.AddDate(0, -1, 0))
		if err != nil {
			return fmt.Errorf("find late game: %w", err)
		}
		if !late {
			return nil
		}
	}

	return uc.sendOnce(chatID, year, now)
}

func (uc *SendYearRecapUseCase) sendOnce(chatID int64, year int, now time.Time) error {
	claimed, err := uc.recapRepo.Claim(chatID, year, now, now.Add(-recapClaimLifetime))
	if err != nil {
		return fmt.Errorf("claim: %w", err)
	}
	if !claimed {
		return nil
	}

	sendErr := uc.send(chatID, year, now.Location())
	if sendErr != nil && !errors.Is(sendErr, service.ErrDeliveryUnknown) {
		return errors.Join(sendErr, uc.recapRepo.Release(chatID, year))
	}
	// A missing recap is better than a second copy of the album.
	if err := uc.recapRepo.MarkSent(chatID, year, now); err != nil {
		return errors.Join(sendErr, fmt.Errorf("mark as sent: %w", err))
	}

	return sendErr
}

func yearRange(year int, loc *time.Location) (from time.Time, to time.Time) {
	from = time.Date(year, time.January, 1, 0, 0, 0, 0, loc)

	return from, from.AddDate(1, 0, 0)
}

func (uc *SendYearRecapUseCase) send(chatID int64, year int, loc *time.Location) error {
	from, to := yearRange(year, loc)

	games, err := uc.recapRepo.GetPlayedGames(chatID, from, to)
	if err != nil {
		return fmt.Errorf("load games: %w", err)
	}
	if len(games) == 0 {
		return nil
	}
	duels, err := uc.recapRepo.GetClosedDuels(chatID, from, to)
	if err != nil {
		return fmt.Errorf("load duels: %w", err)
	}
	recap := domain.NewYearRecap(year, games, duels, loc)

	chat, err := uc.chatRepo.Get(chatID)
	if err != nil {
		return fmt.Errorf("load chat: %w", err)
	}
	pictures, err := uc.painter.Paint(chat.Title.String, recap)
	if err != nil {
		return err
	}

	captionKey := "recap album caption"
	if !recap.HasEnoughData() {
		captionKey = "recap consolation caption"
	}
	caption := uc.trans.Get(captionKey, translator.Config{
		Args: map[string]string{"%year": strconv.Itoa(year)},
	})
	if err := uc.sender.SendPictures(chatID, caption, pictures); err != nil {
		return fmt.Errorf("send pictures: %w", err)
	}

	return nil
}
