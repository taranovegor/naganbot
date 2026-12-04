package repository

import (
	"github.com/google/uuid"
	"github.com/taranovegor/naganbot/domain"
	"gorm.io/gorm"
	"time"
)

type GameRepository struct {
	orm *gorm.DB
}

var _ domain.GameRepository = (*GameRepository)(nil)

func NewGameRepository(
	orm *gorm.DB,
) *GameRepository {
	return &GameRepository{
		orm: orm,
	}
}

func (repo GameRepository) GetByID(id uuid.UUID) (*domain.Game, error) {
	var game domain.Game
	err := repo.orm.Where("id = ?", id).First(&game).Error
	return &game, err
}

func (repo GameRepository) GetLatestGamesInChat(chatID int64, limit int) ([]domain.Game, error) {
	var games []domain.Game
	err := repo.getQueryByChat(chatID).
		Where("played_at IS NOT NULL").
		Order("played_at DESC").
		Limit(limit).
		Find(&games).
		Error

	return games, err
}

func (repo GameRepository) GetLatestForChat(chatID int64) (*domain.Game, error) {
	var game domain.Game
	err := repo.getQueryByChat(chatID).
		Order("created_at DESC").
		First(&game).
		Error
	return &game, err
}

func (repo GameRepository) GetActiveForChat(chatID int64, expiredBefore time.Time) (*domain.Game, error) {
	var game domain.Game
	err := repo.getQueryByChat(chatID).
		Scopes(notExpired(expiredBefore)).
		Order("created_at DESC").
		First(&game).
		Error
	return &game, err
}

func (repo GameRepository) GetActiveCountdownGames(expiredBefore time.Time) ([]*domain.Game, error) {
	var games []*domain.Game
	err := repo.orm.
		Preload("Gunslingers", func(db *gorm.DB) *gorm.DB {
			return db.Order("joined_at ASC")
		}).
		Scopes(notExpired(expiredBefore)).
		Where("mode = ?", domain.GameModeCountdown).
		Find(&games).
		Error

	return games, err
}

func (repo GameRepository) Store(game *domain.Game) error {
	return repo.orm.Create(game).Error
}

func (repo GameRepository) Update(game *domain.Game) error {
	return repo.orm.Updates(game).Error
}

func (repo GameRepository) HasPlayedSince(chatID int64, since time.Time) bool {
	var counter int64
	repo.orm.Model(&domain.Game{}).
		Where("chat_id = ?", chatID).
		Where("played_at >= ?", since).
		Count(&counter)

	return counter > 0
}

// notExpired keeps unplayed games, except countdown lobbies without a running
// timer where domain.LobbyTimeoutPlayers joined before expiredBefore, and
// lobbies abandoned before a newer game of the chat was played.
func notExpired(expiredBefore time.Time) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.
			Where("games.played_at IS NULL").
			Where("NOT EXISTS (SELECT 1 FROM games AS later WHERE later.chat_id = games.chat_id AND later.played_at IS NOT NULL AND later.created_at > games.created_at)").
			Where(
				"games.mode <> ? "+
					"OR (SELECT COUNT(*) FROM gunslingers WHERE gunslingers.game_id = games.id) >= ? "+
					"OR (SELECT COUNT(*) FROM gunslingers WHERE gunslingers.game_id = games.id AND gunslingers.joined_at < ?) < ?",
				domain.GameModeCountdown,
				domain.CountdownMinPlayers,
				expiredBefore, domain.LobbyTimeoutPlayers,
			)
	}
}

func (repo GameRepository) getQueryByChat(chatID int64) *gorm.DB {
	return repo.orm.
		Preload("Gunslingers", func(db *gorm.DB) *gorm.DB {
			return db.Order("joined_at ASC")
		}).
		Preload("Gunslingers.Player").
		Preload("Owner").
		Where("chat_id = ?", chatID)
}
