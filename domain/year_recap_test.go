package domain

import (
	"database/sql"
	"testing"
	"time"
)

var (
	ann = User{ID: 1, Username: "ann"}
	bob = User{ID: 2, Username: "bob"}
	cat = User{ID: 3, Username: "cat"}
)

func recapGame(playedAt time.Time, owner User, victim User) *Game {
	game := &Game{OwnerID: owner.ID, CreatedAt: playedAt, PlayedAt: sql.NullTime{Time: playedAt, Valid: true}}
	for _, player := range []User{ann, bob, cat} {
		game.Gunslingers = append(game.Gunslingers, &Gunslinger{
			PlayerID: player.ID, Player: player, ShotHimself: player.ID == victim.ID,
		})
	}
	return game
}

func recapDuel(challenger User, opponent User, loser *User) *Duel {
	duel := &Duel{ChallengerID: challenger.ID, Challenger: challenger, OpponentID: opponent.ID, Opponent: opponent}
	if loser == nil {
		duel.MarkAsDeclined()
	} else {
		duel.MarkAsPlayed(loser.ID, "")
	}
	return duel
}

func expectLeader(t *testing.T, name string, ranking []PlayerScore, player User, value int, total int) {
	t.Helper()
	if len(ranking) == 0 {
		t.Fatalf("%s: expected a leader, got an empty ranking", name)
	}
	if got := ranking[0]; got.Player.ID != player.ID || got.Value != value || got.Total != total {
		t.Errorf("%s: expected %s with %d of %d, got %+v", name, player.Username, value, total, got)
	}
}

func TestNewYearRecapRanksPlayers(t *testing.T) {
	friday := time.Date(2026, time.March, 6, 12, 0, 0, 0, time.UTC)
	var games []*Game
	// Ann is shot in 6 games of 10 and owns all of them, bob is shot in 3, cat in 1.
	for i, victim := range []User{bob, ann, ann, ann, cat, bob, bob, ann, ann, ann} {
		owner := cat
		if victim.ID == ann.ID {
			owner = ann
		}
		games = append(games, recapGame(friday.AddDate(0, 0, 7*i), owner, victim))
	}

	recap := NewYearRecap(2026, games, nil, time.UTC)

	if !recap.HasEnoughData() || recap.Games != 10 || recap.Players != 3 {
		t.Fatalf("unexpected totals: %+v", recap)
	}
	if recap.GamesByMonth[2] != 4 || recap.GamesByMonth[3] != 4 || recap.GamesByMonth[4] != 2 {
		t.Errorf("unexpected months: %v", recap.GamesByMonth)
	}
	if recap.ShotsByWeekday[time.Friday] != 10 {
		t.Errorf("unexpected weekdays: %v", recap.ShotsByWeekday)
	}
	expectLeader(t, "most shot", recap.MostShot, ann, 6, 10)
	expectLeader(t, "luckiest", recap.Luckiest, cat, 1, 10)
	expectLeader(t, "longest alive", recap.LongestAlive, cat, 5, 10)
	expectLeader(t, "most active", recap.MostActive, ann, 10, 10)
	expectLeader(t, "top owner", recap.TopOwners, ann, 6, 10)
	expectLeader(t, "shot owner", recap.ShotOwners, ann, 6, 6)
	if len(recap.ShotOwners) != 2 {
		t.Errorf("expected only owners who were shot in their own game, got %+v", recap.ShotOwners)
	}
}

func TestNewYearRecapCountsMonthsInTheGivenLocation(t *testing.T) {
	game := recapGame(time.Date(2026, time.March, 31, 23, 0, 0, 0, time.UTC), ann, bob)

	recap := NewYearRecap(2026, []*Game{game}, nil, time.FixedZone("UTC+3", 3*60*60))

	if recap.GamesByMonth[time.April-1] != 1 {
		t.Errorf("expected the game to be counted in April, got %v", recap.GamesByMonth)
	}
	if recap.HasEnoughData() {
		t.Error("expected one game not to be enough")
	}
	if recap.Luckiest != nil {
		t.Errorf("expected no luckiest player after one game, got %+v", recap.Luckiest)
	}
}

func TestNewYearRecapDuels(t *testing.T) {
	duels := []*Duel{
		recapDuel(ann, bob, &bob), recapDuel(bob, ann, &bob), recapDuel(ann, bob, &ann),
		recapDuel(cat, ann, &cat), recapDuel(ann, cat, nil), recapDuel(bob, cat, nil),
	}

	few := NewYearRecap(2026, nil, duels, time.UTC)
	if few.DuelWinners != nil || few.DuelDecliners != nil || few.TopRivalry != nil {
		t.Fatalf("expected no duel rankings after %d played duels", few.DuelsPlayed)
	}

	recap := NewYearRecap(2026, nil, append(duels, recapDuel(cat, bob, &cat)), time.UTC)
	expectLeader(t, "winners", recap.DuelWinners, ann, 3, 4)
	expectLeader(t, "decliners", recap.DuelDecliners, cat, 2, 2)
	if r := recap.TopRivalry; r == nil || r.First.ID != ann.ID || r.FirstWins != 2 || r.SecondWins != 1 {
		t.Errorf("unexpected rivalry: %+v", r)
	}
}

func TestNewYearRecapCountsALateGameInTheMonthOfItsCreation(t *testing.T) {
	game := recapGame(time.Date(2027, time.January, 5, 12, 0, 0, 0, time.UTC), ann, bob)
	game.CreatedAt = time.Date(2026, time.December, 30, 12, 0, 0, 0, time.UTC)

	recap := NewYearRecap(2026, []*Game{game}, nil, time.UTC)

	if want := [12]int{11: 1}; recap.GamesByMonth != want {
		t.Fatalf("expected one December game, got %v", recap.GamesByMonth)
	}
}

func TestNewYearRecapFindsTheLongestDayStreak(t *testing.T) {
	loc := time.FixedZone("UTC+3", 3*60*60)
	at := func(month time.Month, day int, hour int) *Game {
		return recapGame(time.Date(2026, month, day, hour, 0, 0, 0, loc).UTC(), ann, bob)
	}

	for name, test := range map[string]struct {
		games []*Game
		want  int
	}{
		"no games":           {nil, 0},
		"gaps only":          {[]*Game{at(time.March, 1, 12), at(time.March, 3, 12)}, 1},
		"longest is first":   {[]*Game{at(time.March, 1, 12), at(time.March, 2, 12), at(time.March, 3, 12), at(time.March, 5, 12), at(time.March, 6, 12)}, 3},
		"across months":      {[]*Game{at(time.March, 31, 23), at(time.April, 1, 1)}, 2},
		"two games in a day": {[]*Game{at(time.March, 1, 1), at(time.March, 1, 23), at(time.March, 2, 12)}, 2},
	} {
		if got := NewYearRecap(2026, test.games, nil, loc).DayStreak; got != test.want {
			t.Errorf("%s: expected %d days, got %d", name, test.want, got)
		}
	}
}
