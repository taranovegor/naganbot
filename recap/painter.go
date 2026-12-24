// Package recap draws the statistics of a year as a set of pictures.
package recap

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/taranovegor/naganbot/domain"
	"github.com/taranovegor/naganbot/translator"
)

// AvatarSource returns the profile photo of a user, or nil if there is none.
type AvatarSource interface {
	Avatar(userID int64) image.Image
}

type Painter struct {
	fonts   fonts
	trans   *translator.Translator
	avatars AvatarSource
	// bot is the username with "@".
	bot string
}

// NewPainter expects the username of the bot without "@".
func NewPainter(trans *translator.Translator, avatars AvatarSource, username string) (*Painter, error) {
	f, err := loadFonts()
	if err != nil {
		return nil, err
	}

	return &Painter{fonts: f, trans: trans, avatars: avatars, bot: "@" + username}, nil
}

// Paint returns PNG pictures in the order in which they are shown.
// Nominations that nobody qualifies for are left out. A year with too little data
// gets a single consolation picture.
func (p *Painter) Paint(chatTitle string, recap domain.YearRecap) ([][]byte, error) {
	if !recap.HasEnoughData() {
		return p.render([]card{p.consolation(recap)})
	}

	return p.render(p.cards(chatTitle, recap))
}

func (p *Painter) render(cards []card) ([][]byte, error) {
	avatars := make(map[int64]image.Image)
	for _, c := range cards {
		if winner, ok := c.(playerCard); ok {
			if _, loaded := avatars[winner.playerID]; !loaded {
				avatars[winner.playerID] = p.avatars.Avatar(winner.playerID)
			}
		}
	}

	pictures := make([][]byte, 0, len(cards))
	for _, c := range cards {
		drawn, err := c.draw(p.fonts, avatars)
		if err != nil {
			return nil, fmt.Errorf("draw card: %w", err)
		}

		var picture bytes.Buffer
		if err := png.Encode(&picture, drawn.img); err != nil {
			return nil, fmt.Errorf("encode card: %w", err)
		}
		pictures = append(pictures, picture.Bytes())
	}

	return pictures, nil
}

func (p *Painter) consolation(recap domain.YearRecap) consolationCard {
	games := p.trans.Get("recap consolation games", translator.Config{
		Count: recap.Games,
		Args:  map[string]string{"%year": strconv.Itoa(recap.Year)},
	})

	return consolationCard{
		title: []string{p.trans.Get("recap consolation title 1", translator.Config{}), p.trans.Get("recap consolation title 2", translator.Config{})},
		lines: []string{games, p.trans.Get("recap consolation wish", translator.Config{})},
	}
}

func (p *Painter) kicker(year int) string {
	return p.trans.Get("recap kicker", translator.Config{Args: map[string]string{"%year": strconv.Itoa(year)}})
}

func (p *Painter) cards(chatTitle string, recap domain.YearRecap) []card {
	kicker := p.kicker(recap.Year)

	cards := []card{
		coverCard{
			kicker: p.trans.Get("recap cover", translator.Config{}),
			bot:    p.bot,
			title:  strconv.Itoa(recap.Year),
			chat:   p.fonts.printable(chatTitle),
			stats:  p.totals(recap),
		},
		p.calendar(kicker, recap),
	}

	nominate := func(name string, m motif, ranking []domain.PlayerScore, caption func(domain.PlayerScore) string, unit func(domain.PlayerScore) string) {
		if len(ranking) == 0 {
			return
		}
		var rows []row
		for i, score := range ranking[1:] {
			rows = append(rows, row{strconv.Itoa(i + 2), p.name(score.Player), strconv.Itoa(score.Value), unit(score)})
		}
		cards = append(cards, p.nomination(kicker, name, m, ranking[0], caption(ranking[0]), rows))
	}

	deaths := func(perGames string) func(domain.PlayerScore) string {
		return func(s domain.PlayerScore) string {
			hits := p.plural("recap deaths", s.Value)
			if s.Value == 0 {
				hits = p.trans.Get("recap no deaths", translator.Config{})
			}
			return hits + " " + p.plural(perGames, s.Total)
		}
	}
	counted := func(key string) func(domain.PlayerScore) string {
		return func(s domain.PlayerScore) string { return p.plural(key, s.Value) }
	}

	nominate("recap most shot", crosshair, recap.MostShot, deaths("recap most shot per games"), counted("recap deaths label"))
	nominate("recap luckiest", clover, recap.Luckiest, deaths("recap luckiest per games"), counted("recap deaths label"))
	nominate("recap longest alive", bullets, recap.LongestAlive, counted("recap games alive"), counted("recap games label"))
	nominate("recap most active", graph, recap.MostActive, func(s domain.PlayerScore) string {
		return p.plural("recap games", s.Value) + " " + p.trans.Get("recap of total", translator.Config{
			Args: map[string]string{"%total": strconv.Itoa(s.Total)},
		})
	}, counted("recap games label"))
	nominate("recap top owner", bell, recap.TopOwners, counted("recap owned games"), counted("recap games label"))
	nominate("recap shot owner", king, recap.ShotOwners, counted("recap owned shots"), counted("recap times label"))

	return cards
}

// totals leaves out the day streak if the chat never played two days in a row.
func (p *Painter) totals(recap domain.YearRecap) []stat {
	total := func(name string, count int) stat {
		return stat{
			value: strconv.Itoa(count),
			label: p.plural("recap total "+name, count),
			note:  p.plural("recap total "+name+" note", count),
		}
	}

	stats := []stat{total("games", recap.Games), total("players", recap.Players)}
	if recap.DayStreak > 1 {
		stats = append(stats, total("day streak", recap.DayStreak))
	}

	return stats
}

func (p *Painter) nomination(kicker string, name string, m motif, winner domain.PlayerScore, caption string, rows []row) playerCard {
	return playerCard{
		motif:    m,
		kicker:   kicker,
		bot:      p.bot,
		title:    p.trans.Get(name, translator.Config{}),
		playerID: winner.Player.ID,
		name:     p.name(winner.Player),
		caption:  caption,
		rows:     rows,
	}
}

func (p *Painter) calendar(kicker string, recap domain.YearRecap) calendarCard {
	return calendarCard{
		kicker:   kicker,
		bot:      p.bot,
		title:    p.trans.Get("recap calendar", translator.Config{}),
		weekdays: p.weekdays(recap.ShotsByWeekday),
		months:   p.months(recap.GamesByMonth),
	}
}

func (p *Painter) weekdays(shots [7]int) chart {
	// Statistics start on Sunday, the week in the picture starts on Monday.
	const sunday, monday = 0, 1

	values := append(slices.Clone(shots[monday:]), shots[sunday])
	peak := indexOfMax(values)
	bars := make([]bar, 0, len(values))
	for i, count := range values {
		bars = append(bars, bar{p.numbered("recap short weekday", (i+monday)%len(values)), count})
	}

	return chart{
		headline: stat{
			value: p.numbered("recap weekday", (peak+monday)%len(values)),
			label: p.plural("recap bloodiest weekday", values[peak]),
		},
		bars: bars,
		peak: peak,
	}
}

func (p *Painter) months(games [12]int) chart {
	peak := indexOfMax(games[:])
	bars := make([]bar, 0, len(games))
	for i, count := range games {
		bars = append(bars, bar{p.numbered("recap short month", i+1), count})
	}

	return chart{
		headline: stat{value: p.numbered("recap month", peak+1), label: p.plural("recap busiest month", games[peak])},
		bars:     bars,
		peak:     peak,
	}
}

// numbered returns the text whose key ends with a number, such as the name of a month.
func (p *Painter) numbered(key string, number int) string {
	return p.trans.Get(fmt.Sprintf("%s %d", key, number), translator.Config{})
}

// duels returns a card that is not part of the album. It needs at least one duel winner.
func (p *Painter) duels(kicker string, recap domain.YearRecap) playerCard {
	var rows []row
	if rivalry := recap.TopRivalry; rivalry != nil {
		rows = append(rows, p.fact("recap rivalry", func(letters int) string {
			first, second := shortenPair(p.name(rivalry.First), p.name(rivalry.Second), letters)
			return fmt.Sprintf("%s %d:%d %s", first, rivalry.FirstWins, rivalry.SecondWins, second)
		}))
	}
	if len(recap.DuelDecliners) > 0 {
		decliner := recap.DuelDecliners[0]
		rows = append(rows, p.fact("recap decliner", func(letters int) string {
			return fmt.Sprintf("%s, %s", shorten(p.name(decliner.Player), letters), p.plural("recap declines", decliner.Value))
		}))
	}

	winner := recap.DuelWinners[0]
	caption := p.plural("recap duel wins", winner.Value) + " " + p.plural("recap per duels", winner.Total)

	return p.nomination(kicker, "recap duelist", swords, winner, caption, rows)
}

// fact returns a row with the longest value that is readable next to its label.
// The value function gets the number of letters that it can spend on names: a row
// that is too long would lose its end, not the end of a name.
func (p *Painter) fact(label string, value func(letters int) string) row {
	const (
		maxLetters = 40
		minLetters = 8
	)

	fact := row{left: p.trans.Get(label, translator.Config{})}
	for letters := maxLetters; letters >= minLetters; letters-- {
		fact.right = value(letters)
		if p.fitsRow(fact) {
			break
		}
	}

	return fact
}

func (p *Painter) fitsRow(r row) bool {
	left, leftErr := lineWidth(p.fonts.semiBold, factTextSize, r.left)
	right, rightErr := lineWidth(p.fonts.black, factTextSize, r.right)

	return leftErr == nil && rightErr == nil && left+rowGap+right <= innerWidth
}

func (p *Painter) plural(key string, count int) string {
	return p.trans.Get(key, translator.Config{Count: count})
}

// namelessVariants is the number of texts for players whose names cannot be drawn.
const namelessVariants = 3

func (p *Painter) name(player domain.User) string {
	name := p.fonts.printable(player.Name())
	// Without its emoji a name can come down to a lone separator.
	if strings.ContainsFunc(name, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
		return name
	}

	// The ID picks the variant, so that a player has the same name on every card.
	return p.trans.Get("recap nameless player", translator.Config{
		OneOfMany: int(player.ID%namelessVariants) + 1,
	})
}

func shorten(name string, letters int) string {
	runes := []rune(name)
	if len(runes) <= letters {
		return name
	}

	return withEllipsis(runes[:letters-1])
}

// shortenPair cuts two names to the given number of letters together. A short
// name leaves its spare letters to the other one.
func shortenPair(first string, second string, letters int) (string, string) {
	firstLength, secondLength := utf8.RuneCountInString(first), utf8.RuneCountInString(second)

	return shorten(first, max(letters/2, letters-secondLength)), shorten(second, max(letters/2, letters-firstLength))
}

func indexOfMax(values []int) int {
	best := 0
	for i, value := range values {
		if value > values[best] {
			best = i
		}
	}

	return best
}
