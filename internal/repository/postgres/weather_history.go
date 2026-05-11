package postgres

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"task5/internal/model"
)

type WeatherRepository struct {
	db *gorm.DB
}

func NewWeatherRepository(db *gorm.DB) *WeatherRepository {
	return &WeatherRepository{
		db: db,
	}
}

func (r *WeatherRepository) SaveWeatherHistory(ctx context.Context, history *model.WeatherHistory) error {
	if err := r.db.WithContext(ctx).Create(history).Error; err != nil {
		return fmt.Errorf("failed to save weather history: %w", err)
	}

	return nil
}

func (r *WeatherRepository) GetCitiesByUserID(ctx context.Context, userID uint) ([]string, error) {
	var cities []string

	err := r.db.WithContext(ctx).
		Model(&model.UserCity{}).
		Where("user_id = ?", userID).Pluck("city_name", &cities).Error

	if err != nil {
		return nil, fmt.Errorf("failed to fetch user cities: %w", err)
	}

	return cities, nil
}

func (r *WeatherRepository) GetHistoryByCity(ctx context.Context, userID uint, city string,
	limit, offset int) ([]model.WeatherHistory, error) {
	var history []model.WeatherHistory

	query := r.db.WithContext(ctx).Where("user_id = ?", userID)

	if city != "" && city != "all" {
		query = query.Where("city = ?", city)
	}

	err := query.Order("requested_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&history).Error

	if err != nil {
		return nil, fmt.Errorf("db error while fetching history: %w", err)
	}

	return history, nil
}
