package postgres

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"task5/internal/model"
)

type CityRepository struct {
	db *gorm.DB
}

func NewCityRepository(db *gorm.DB) *CityRepository {

	return &CityRepository{db: db}
}

func (r *CityRepository) ListCities(ctx context.Context, userID uint) ([]model.UserCity, error) {
	var cities []model.UserCity
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&cities).Error

	return cities, err
}

func (r *CityRepository) AddCity(ctx context.Context, city *model.UserCity) error {
	if err := r.db.WithContext(ctx).Save(city).Error; err != nil {
		return fmt.Errorf("failed to add city: %w", err)
	}

	return nil
}

func (r *CityRepository) DeleteCity(ctx context.Context, userID uint, cityID uint) error {
	res := r.db.WithContext(ctx).
		Where("id = ? AND user_id = ?", cityID, userID).
		Delete(&model.UserCity{})

	if res.Error != nil {
		return res.Error
	}

	if res.RowsAffected == 0 {
		return errors.New("city not found or you don't have permission")
	}

	return nil
}
