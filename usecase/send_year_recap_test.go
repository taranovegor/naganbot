package usecase

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/taranovegor/naganbot/domain"
	"github.com/taranovegor/naganbot/service"
	"github.com/taranovegor/naganbot/translator"
)

type fakeRecapRepo struct {
	games    int
	lateAt   time.Time
	claims   map[int]domain.YearRecapClaim
	from, to time.Time
}

func (r *fakeRecapRepo) GetPlayedGames(_ int64, from time.Time, to time.Time) ([]*domain.Game, error) {
	r.from, r.to = from, to
	var games []*domain.Game
	for range r.games {
		game := &domain.Game{OwnerID: 1, CreatedAt: from, PlayedAt: sql.NullTime{Time: from, Valid: true}}
		for id := int64(1); id <= 3; id++ {
			game.Gunslingers = append(game.Gunslingers, &domain.Gunslinger{PlayerID: id, ShotHimself: id == 1})
		}
		games = append(games, game)
	}
	return games, nil
}

func (r *fakeRecapRepo) GetClosedDuels(int64, time.Time, time.Time) ([]*domain.Duel, error) {
	return nil, nil
}

func (r *fakeRecapRepo) HasLateGame(_ int64, _ time.Time, _ time.Time, playedSince time.Time) (bool, error) {
	return !r.lateAt.Before(playedSince), nil
}

func (r *fakeRecapRepo) Claim(_ int64, year int, now time.Time, staleBefore time.Time) (bool, error) {
	if claim, ok := r.claims[year]; ok && (claim.SentAt.Valid || !claim.ClaimedAt.Before(staleBefore)) {
		return false, nil
	}
	r.claims[year] = domain.YearRecapClaim{ClaimedAt: now}
	return true, nil
}

func (r *fakeRecapRepo) MarkSent(_ int64, year int, now time.Time) error {
	claim := r.claims[year]
	claim.SentAt = sql.NullTime{Time: now, Valid: true}
	r.claims[year] = claim
	return nil
}

func (r *fakeRecapRepo) Release(_ int64, year int) error {
	delete(r.claims, year)
	return nil
}

type fakeRecapChats struct{ domain.ChatRepository }

func (fakeRecapChats) Get(id int64) (domain.Chat, error) {
	return *domain.NewChat(id, "Chat", ""), nil
}

type fakePainter struct{}

func (fakePainter) Paint(string, domain.YearRecap) ([][]byte, error) {
	return [][]byte{{1}, {2}}, nil
}

type fakePictureSender struct {
	sent int
	err  error
}

func (s *fakePictureSender) SendPictures(int64, string, [][]byte) error {
	if s.err != nil {
		return s.err
	}
	s.sent++
	return nil
}

func newRecapUseCase(games int) (*SendYearRecapUseCase, *fakeRecapRepo, *fakePictureSender) {
	repo := &fakeRecapRepo{games: games, claims: map[int]domain.YearRecapClaim{}}
	sender := &fakePictureSender{}
	trans := translator.NewTranslator("ru", translator.RecapTranslations)
	return NewSendYearRecapUseCase(repo, fakeRecapChats{}, fakePainter{}, sender, trans), repo, sender
}

var january = time.Date(2027, time.January, 3, 12, 0, 0, 0, time.UTC)

func TestSendYearRecapSendsThePreviousYearOnce(t *testing.T) {
	uc, repo, sender := newRecapUseCase(10)

	for range 2 {
		if err := uc.AfterGame(1, january); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if sender.sent != 1 {
		t.Fatalf("expected one album, got %d", sender.sent)
	}
	if repo.from.Year() != 2026 || !repo.to.Equal(time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("expected the year 2026, got %s - %s", repo.from, repo.to)
	}
}

func TestSendYearRecapSendsTheEndingYearOnItsLastDay(t *testing.T) {
	uc, repo, sender := newRecapUseCase(10)
	lastDay := time.Date(2026, time.December, 31, 12, 0, 0, 0, time.UTC)

	for _, step := range []struct {
		now  time.Time
		sent int
	}{{lastDay.AddDate(0, 0, -1), 0}, {lastDay, 1}, {january, 1}} {
		if err := uc.AfterGame(1, step.now); err != nil || sender.sent != step.sent {
			t.Fatalf("on %s: expected %d albums, got %d, err %v", step.now, step.sent, sender.sent, err)
		}
	}
	if repo.from.Year() != 2026 {
		t.Fatalf("expected the year 2026, got %d", repo.from.Year())
	}
}

func TestSendYearRecapSkipsEmptyYears(t *testing.T) {
	uc, _, sender := newRecapUseCase(0)
	if err := uc.AfterGame(1, january); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sender.sent != 0 {
		t.Fatal("expected no albums")
	}
}

func TestSendYearRecapTriesAgainAfterAFailure(t *testing.T) {
	uc, _, sender := newRecapUseCase(10)
	sender.err = errors.New("telegram is down")
	if err := uc.AfterGame(1, january); !errors.Is(err, sender.err) {
		t.Fatalf("expected the send error, got %v", err)
	}

	sender.err = nil
	if err := uc.AfterGame(1, january); err != nil || sender.sent != 1 {
		t.Fatalf("expected the second attempt to send, err %v, sent %d", err, sender.sent)
	}
}

func TestSendYearRecapDoesNotRepeatAnUnknownDelivery(t *testing.T) {
	uc, _, sender := newRecapUseCase(10)
	sender.err = fmt.Errorf("%w: connection reset", service.ErrDeliveryUnknown)
	if err := uc.AfterGame(1, january); !errors.Is(err, service.ErrDeliveryUnknown) {
		t.Fatalf("expected the send error, got %v", err)
	}

	sender.err = nil
	if err := uc.AfterGame(1, january.Add(48*time.Hour)); err != nil || sender.sent != 0 {
		t.Fatalf("expected no second attempt, err %v, sent %d", err, sender.sent)
	}
}

func TestSendYearRecapTakesOverAClaimLeftByAStoppedBot(t *testing.T) {
	uc, repo, sender := newRecapUseCase(10)
	repo.claims[2026] = domain.YearRecapClaim{ClaimedAt: january}

	for _, step := range []struct {
		after time.Duration
		sent  int
	}{{time.Hour, 0}, {24 * time.Hour, 1}, {48 * time.Hour, 1}} {
		if err := uc.AfterGame(1, january.Add(step.after)); err != nil || sender.sent != step.sent {
			t.Fatalf("after %s: expected %d albums, got %d, err %v", step.after, step.sent, sender.sent, err)
		}
	}
}

func TestSendYearRecapConsolesChatsWithLittleData(t *testing.T) {
	uc, _, sender := newRecapUseCase(1)
	if err := uc.AfterGame(1, january); err != nil || sender.sent != 1 {
		t.Fatalf("expected a consolation, err %v, sent %d", err, sender.sent)
	}
}

func TestSendYearRecapAfterJanuaryOnlyIfALateGameIsRecent(t *testing.T) {
	uc, repo, sender := newRecapUseCase(10)
	march := january.AddDate(0, 2, 0)

	for _, lateAt := range []time.Time{{}, january} {
		repo.lateAt = lateAt
		if err := uc.AfterGame(1, march); err != nil || len(repo.claims) != 0 {
			t.Fatalf("expected March to be ignored, err %v, claims %v", err, repo.claims)
		}
	}

	repo.lateAt = march
	for range 2 {
		if err := uc.AfterGame(1, march); err != nil || sender.sent != 1 {
			t.Fatalf("expected exactly one album, err %v, sent %d", err, sender.sent)
		}
	}
}
