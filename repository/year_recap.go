package repository

import (
	"time"

	"github.com/taranovegor/naganbot/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type YearRecapRepository struct {
	orm *gorm.DB
}

var _ domain.YearRecapRepository = (*YearRecapRepository)(nil)

func NewYearRecapRepository(orm *gorm.DB) *YearRecapRepository {
	return &YearRecapRepository{orm: orm}
}

func (repo YearRecapRepository) GetPlayedGames(chatID int64, from time.Time, to time.Time) ([]*domain.Game, error) {
	var games []*domain.Game
	err := repo.orm.
		Preload("Gunslingers.Player").
		Where("chat_id = ? AND created_at >= ? AND created_at < ?", chatID, from, to).
		Where("played_at IS NOT NULL").
		Order("played_at ASC").
		Find(&games).
		Error

	return games, err
}

func (repo YearRecapRepository) GetClosedDuels(chatID int64, from time.Time, to time.Time) ([]*domain.Duel, error) {
	var duels []*domain.Duel
	err := repo.orm.
		Preload("Challenger").
		Preload("Opponent").
		Where("chat_id = ? AND created_at >= ? AND created_at < ?", chatID, from, to).
		Where("played_at IS NOT NULL OR declined_at IS NOT NULL").
		Order("created_at ASC").
		Find(&duels).
		Error

	return duels, err
}

func (repo YearRecapRepository) HasLateGame(chatID int64, from time.Time, to time.Time, playedSince time.Time) (bool, error) {
	var count int64
	err := repo.orm.Model(&domain.Game{}).
		Where("chat_id = ? AND created_at >= ? AND created_at < ?", chatID, from, to).
		Where("played_at >= ?", playedSince).
		Count(&count).
		Error

	return count > 0, err
}

func (repo YearRecapRepository) Claim(chatID int64, year int, now time.Time, staleBefore time.Time) (bool, error) {
	res := repo.orm.
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&domain.YearRecapClaim{ChatID: chatID, Year: year, ClaimedAt: now})
	if res.Error != nil || res.RowsAffected > 0 {
		return res.Error == nil, res.Error
	}

	res = repo.orm.Model(&domain.YearRecapClaim{}).
		Where("chat_id = ? AND year = ?", chatID, year).
		Where("sent_at IS NULL AND claimed_at < ?", staleBefore).
		Update("claimed_at", now)

	return res.RowsAffected > 0, res.Error
}

func (repo YearRecapRepository) MarkSent(chatID int64, year int, now time.Time) error {
	return repo.orm.Model(&domain.YearRecapClaim{}).
		Where("chat_id = ? AND year = ?", chatID, year).
		Update("sent_at", now).
		Error
}

func (repo YearRecapRepository) Release(chatID int64, year int) error {
	return repo.orm.
		Where("chat_id = ? AND year = ?", chatID, year).
		Delete(&domain.YearRecapClaim{}).
		Error
}
