package domain

import (
	"database/sql"
	"sort"
	"time"
)

const (
	recapMinGames   = 10
	recapMinPlayers = 3
	recapMinDuels   = 5

	// recapMinPlayerGames keeps players with one or two games out of the survival rate ranking.
	recapMinPlayerGames = 10

	recapRankingSize = 3
)

// YearRecapClaim marks the recap of a year as taken for sending, so that a chat gets it once.
// SentAt is null until the sending is finished.
type YearRecapClaim struct {
	ChatID    int64 `gorm:"primaryKey;autoIncrement:false"`
	Year      int   `gorm:"primaryKey;autoIncrement:false"`
	ClaimedAt time.Time
	SentAt    sql.NullTime
}

type YearRecapRepository interface {
	// GetPlayedGames returns played games created in [from, to), in the order they were played, with their gunslingers and players.
	GetPlayedGames(chatID int64, from time.Time, to time.Time) ([]*Game, error)
	// GetClosedDuels returns played and declined duels created in [from, to), oldest first, with both players.
	GetClosedDuels(chatID int64, from time.Time, to time.Time) ([]*Duel, error)
	// HasLateGame reports whether a game created in [from, to) was played at playedSince or later.
	HasLateGame(chatID int64, from time.Time, to time.Time, playedSince time.Time) (bool, error)
	// Claim reports whether the caller may send the recap. It takes over an unfinished claim made before staleBefore.
	Claim(chatID int64, year int, now time.Time, staleBefore time.Time) (bool, error)
	// MarkSent finishes the claim, so that the recap is never claimed again.
	MarkSent(chatID int64, year int, now time.Time) error
	// Release undoes Claim, so that the recap can be claimed again.
	Release(chatID int64, year int) error
}

// PlayerScore is a player's result in one ranking. Total is the number of games
// or duels that Value is counted from.
type PlayerScore struct {
	Player User
	Value  int
	Total  int
}

// Rivalry is a pair of players with the number of duels each of them won.
type Rivalry struct {
	First      User
	Second     User
	FirstWins  int
	SecondWins int
}

func (r Rivalry) Duels() int {
	return r.FirstWins + r.SecondWins
}

// YearRecap holds the statistics of one chat for one year. Rankings are ordered
// from the best place and are empty when nobody qualifies.
type YearRecap struct {
	Year    int
	Games   int
	Players int
	// DayStreak is the longest run of days in a row with a game.
	DayStreak int

	GamesByMonth   [12]int
	ShotsByWeekday [7]int

	MostShot     []PlayerScore
	Luckiest     []PlayerScore
	LongestAlive []PlayerScore
	MostActive   []PlayerScore
	TopOwners    []PlayerScore
	// ShotOwners ranks players by the number of games that they created and were shot in.
	ShotOwners []PlayerScore

	DuelsPlayed   int
	DuelWinners   []PlayerScore
	DuelDecliners []PlayerScore
	TopRivalry    *Rivalry
}

type playerTally struct {
	player     User
	games      int
	shots      int
	owned      int
	ownedShots int
	streak     int
	bestStreak int
	duels      int
	duelWins   int
	challenges int
	declines   int
}

type playerTallies map[int64]*playerTally

func (t playerTallies) of(id int64, player User) *playerTally {
	tally, ok := t[id]
	if !ok {
		player.ID = id
		tally = &playerTally{player: player}
		t[id] = tally
	}

	return tally
}

// NewYearRecap expects played games and closed duels of the year, oldest first.
// Months and weekdays are counted in loc.
func NewYearRecap(year int, games []*Game, duels []*Duel, loc *time.Location) YearRecap {
	recap := YearRecap{Year: year, Games: len(games)}
	tallies := make(playerTallies)

	for _, game := range games {
		recap.addGame(game, tallies, loc)
	}
	recap.Players = len(tallies)
	recap.DayStreak = longestDayStreak(games, loc)
	recap.addDuels(duels, tallies)

	total := func(t *playerTally) int { return t.games }
	recap.MostShot = tallies.rank(func(t *playerTally) int { return t.shots }, total)
	recap.LongestAlive = tallies.rank(func(t *playerTally) int { return t.bestStreak }, total)
	recap.MostActive = tallies.rank(total, func(*playerTally) int { return recap.Games })
	recap.TopOwners = tallies.rank(func(t *playerTally) int { return t.owned }, total)
	recap.ShotOwners = tallies.rank(
		func(t *playerTally) int { return t.ownedShots },
		func(t *playerTally) int { return t.owned },
	)
	recap.Luckiest = tallies.rankLuckiest()

	return recap
}

// HasEnoughData reports whether the year had enough games and players for the rankings to mean something.
func (r *YearRecap) HasEnoughData() bool {
	return r.Games >= recapMinGames && r.Players >= recapMinPlayers
}

func (r *YearRecap) addGame(game *Game, tallies playerTallies, loc *time.Location) {
	playedAt := game.PlayedAt.Time.In(loc)
	// A late game is played in the next year, but it belongs to the month when it was created.
	r.GamesByMonth[game.CreatedAt.In(loc).Month()-time.January]++

	for _, gunslinger := range game.Gunslingers {
		tally := tallies.of(gunslinger.PlayerID, gunslinger.Player)
		isOwner := gunslinger.PlayerID == game.OwnerID

		tally.games++
		if isOwner {
			tally.owned++
		}

		if !gunslinger.ShotHimself {
			tally.streak++
			tally.bestStreak = max(tally.bestStreak, tally.streak)
			continue
		}

		tally.streak = 0
		tally.shots++
		if isOwner {
			tally.ownedShots++
		}
		r.ShotsByWeekday[playedAt.Weekday()]++
	}
}

// longestDayStreak expects games in the order they were played.
func longestDayStreak(games []*Game, loc *time.Location) int {
	var previous time.Time
	longest, current := 0, 0
	for _, game := range games {
		day := StartOfDay(game.PlayedAt.Time.In(loc))
		if day.Equal(previous) {
			continue
		}

		if day.Equal(previous.AddDate(0, 0, 1)) {
			current++
		} else {
			current = 1
		}
		longest = max(longest, current)
		previous = day
	}

	return longest
}

func (r *YearRecap) addDuels(duels []*Duel, tallies playerTallies) {
	rivalries := make(map[[2]int64]*Rivalry)

	for _, duel := range duels {
		challenger := tallies.of(duel.ChallengerID, duel.Challenger)
		opponent := tallies.of(duel.OpponentID, duel.Opponent)

		opponent.challenges++
		if duel.IsDeclined() {
			opponent.declines++
			continue
		}

		r.DuelsPlayed++
		challenger.duels++
		opponent.duels++

		winner := challenger
		if duel.LoserID == duel.ChallengerID {
			winner = opponent
		}
		winner.duelWins++

		first, second := challenger.player, opponent.player
		if first.ID > second.ID {
			first, second = second, first
		}
		key := [2]int64{first.ID, second.ID}
		rivalry, ok := rivalries[key]
		if !ok {
			rivalry = &Rivalry{First: first, Second: second}
			rivalries[key] = rivalry
		}
		if winner.player.ID == first.ID {
			rivalry.FirstWins++
		} else {
			rivalry.SecondWins++
		}
		if r.TopRivalry == nil || rivalry.Duels() > r.TopRivalry.Duels() {
			r.TopRivalry = rivalry
		}
	}

	if r.DuelsPlayed < recapMinDuels {
		r.TopRivalry = nil
		return
	}

	r.DuelWinners = tallies.rank(
		func(t *playerTally) int { return t.duelWins },
		func(t *playerTally) int { return t.duels },
	)
	r.DuelDecliners = tallies.rank(
		func(t *playerTally) int { return t.declines },
		func(t *playerTally) int { return t.challenges },
	)
}

// rank orders players by value. If values are equal, the player with the smaller total goes first.
func (t playerTallies) rank(value func(*playerTally) int, total func(*playerTally) int) []PlayerScore {
	var scores []PlayerScore
	for _, tally := range t {
		if v := value(tally); v > 0 {
			scores = append(scores, PlayerScore{Player: tally.player, Value: v, Total: total(tally)})
		}
	}

	return topScores(scores, func(a, b PlayerScore) int {
		if a.Value != b.Value {
			return b.Value - a.Value
		}
		return a.Total - b.Total
	})
}

// rankLuckiest orders players by the share of games in which they were shot, lowest first.
// It is empty when there is nobody to compare the leader with.
func (t playerTallies) rankLuckiest() []PlayerScore {
	var scores []PlayerScore
	for _, tally := range t {
		if tally.games >= recapMinPlayerGames {
			scores = append(scores, PlayerScore{Player: tally.player, Value: tally.shots, Total: tally.games})
		}
	}
	if len(scores) < 2 {
		return nil
	}

	return topScores(scores, func(a, b PlayerScore) int {
		if diff := a.Value*b.Total - b.Value*a.Total; diff != 0 {
			return diff
		}
		return b.Total - a.Total
	})
}

// topScores sorts by compare, which returns a negative number when a goes before b.
func topScores(scores []PlayerScore, compare func(a, b PlayerScore) int) []PlayerScore {
	sort.Slice(scores, func(i, j int) bool {
		if order := compare(scores[i], scores[j]); order != 0 {
			return order < 0
		}
		return scores[i].Player.ID < scores[j].Player.ID
	})

	return scores[:min(len(scores), recapRankingSize)]
}
