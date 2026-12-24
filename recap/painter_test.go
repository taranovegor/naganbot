package recap

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/taranovegor/naganbot/domain"
	"github.com/taranovegor/naganbot/translator"
)

type fakeAvatars struct{}

func (fakeAvatars) Avatar(userID int64) image.Image {
	if userID != 1 {
		return nil
	}
	avatar := image.NewRGBA(image.Rect(0, 0, 640, 480))
	draw.Draw(avatar, avatar.Bounds(), image.NewUniform(color.RGBA{0x40, 0x90, 0x90, 0xFF}), image.Point{}, draw.Src)
	draw.Draw(avatar, image.Rect(200, 100, 440, 480), image.NewUniform(color.RGBA{0xF0, 0xC0, 0x90, 0xFF}), image.Point{}, draw.Src)
	return avatar
}

func newTestPainter(t *testing.T) *Painter {
	t.Helper()
	painter, err := NewPainter(translator.NewTranslator("ru", translator.RecapTranslations), fakeAvatars{}, "naganbot")
	if err != nil {
		t.Fatalf("create painter: %v", err)
	}
	return painter
}

func fullRecap() domain.YearRecap {
	ann := domain.User{ID: 1, Username: "ann_the_gunslinger"}
	bob := domain.User{ID: 2, FirstName: "Борис 🔫", LastName: "Бритва"}
	emoji := domain.User{ID: 3, FirstName: "🔥🔥"}
	long := domain.User{ID: 4, FirstName: strings.Repeat("Длинноимённый ", 5)}
	ranking := func(users ...domain.User) []domain.PlayerScore {
		var scores []domain.PlayerScore
		for i, user := range users {
			scores = append(scores, domain.PlayerScore{Player: user, Value: 14 - 3*i, Total: 121})
		}
		return scores
	}

	return domain.YearRecap{
		Year: 2026, Games: 214, Players: 17, DayStreak: 23,
		GamesByMonth:   [12]int{12, 9, 24, 18, 0, 11, 7, 15, 22, 28, 20, 16},
		ShotsByWeekday: [7]int{20, 30, 31, 28, 41, 52, 39},
		MostShot:       ranking(ann, bob, long),
		Luckiest:       ranking(bob, ann),
		LongestAlive:   ranking(emoji, ann, bob),
		MostActive:     ranking(long, bob, ann),
		TopOwners:      ranking(ann, emoji, bob),
		ShotOwners:     ranking(bob),
		DuelsPlayed:    20,
		DuelWinners:    ranking(ann, bob),
		DuelDecliners:  ranking(emoji),
		TopRivalry:     &domain.Rivalry{First: ann, Second: bob, FirstWins: 5, SecondWins: 4},
	}
}

// allCards includes the duel card, which the album leaves out.
func allCards(painter *Painter) []card {
	recap := fullRecap()

	return append(painter.cards("Chat", recap), painter.duels("", recap))
}

// Set RECAP_PREVIEW_DIR to write the pictures there and look at them.
func TestPaintDrawsEveryNomination(t *testing.T) {
	pictures, err := newTestPainter(t).Paint("Клуб любителей рулетки 🎲", fullRecap())
	if err != nil {
		t.Fatalf("paint: %v", err)
	}
	// Telegram splits more than 10 pictures into several messages.
	if len(pictures) != 8 {
		t.Fatalf("expected 8 pictures, got %d", len(pictures))
	}

	for i, picture := range pictures {
		img, err := png.Decode(bytes.NewReader(picture))
		if err != nil {
			t.Fatalf("decode picture %d: %v", i, err)
		}
		if img.Bounds() != image.Rect(0, 0, cardWidth, cardHeight) {
			t.Errorf("picture %d has bounds %s", i, img.Bounds())
		}
		if dir := os.Getenv("RECAP_PREVIEW_DIR"); dir != "" {
			if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.png", i+1)), picture, 0o644); err != nil {
				t.Fatalf("write preview: %v", err)
			}
		}
	}
}

func TestPaintLeavesOutEmptyNominations(t *testing.T) {
	pictures, err := newTestPainter(t).Paint("", domain.YearRecap{Year: 2026, Games: 10, Players: 3})
	if err != nil {
		t.Fatalf("paint: %v", err)
	}
	if len(pictures) != 2 {
		t.Fatalf("expected the cover and the calendar only, got %d pictures", len(pictures))
	}
}

func TestPaintConsolesWhenThereIsLittleData(t *testing.T) {
	pictures, err := newTestPainter(t).Paint("Chat", domain.YearRecap{Year: 2026, Games: 4, Players: 6})
	if err != nil || len(pictures) != 1 {
		t.Fatalf("expected one picture, got %d, err %v", len(pictures), err)
	}
	if dir := os.Getenv("RECAP_PREVIEW_DIR"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, "consolation.png"), pictures[0], 0o644); err != nil {
			t.Fatalf("write preview: %v", err)
		}
	}
}

func TestEveryRecapTextIsTranslated(t *testing.T) {
	painter := newTestPainter(t)
	for _, c := range allCards(painter) {
		if text := fmt.Sprintf("%+v", c); strings.Contains(text, "recap ") {
			t.Errorf("found an untranslated key in %s", text)
		}
	}
}

func TestLongRivalNamesKeepTheScore(t *testing.T) {
	recap := fullRecap()
	recap.TopRivalry.Second = domain.User{ID: 9, FirstName: strings.Repeat("Константин ", 4)}
	painter := newTestPainter(t)

	rivalry := painter.duels("", recap).rows[0]
	if !painter.fitsRow(rivalry) || !strings.Contains(rivalry.right, "… 5:4 Конст") {
		t.Errorf("expected shortened names around the score, got %q", rivalry.right)
	}
}

func TestNameWithoutLettersIsReplaced(t *testing.T) {
	painter := newTestPainter(t)
	nameless := painter.name(domain.User{FirstName: "🔥"})
	if got := painter.name(domain.User{FirstName: "🔥 | 🔥"}); got != nameless {
		t.Errorf("expected %q, got %q", nameless, got)
	}
}

func TestTitlesHaveOneSize(t *testing.T) {
	const (
		// attempts are enough to meet every variant of every title.
		attempts = 300
		// tolerance is a difference in pixels that is not visible.
		tolerance = 2
	)
	painter := newTestPainter(t)

	tooWide := map[string]float64{}
	for range attempts {
		for _, c := range allCards(painter) {
			var title string
			switch c := c.(type) {
			case calendarCard:
				title = c.title
			case playerCard:
				title = c.title
			}
			width, err := lineWidth(painter.fonts.black, titleSize, title)
			if err != nil {
				t.Fatalf("measure %q: %v", title, err)
			}
			if width > innerWidth+tolerance {
				tooWide[title] = width
			}
		}
	}
	if len(tooWide) > 0 {
		t.Errorf("titles do not fit into %d pixels: %v", innerWidth, tooWide)
	}
}
