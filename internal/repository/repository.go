package repository

import (
	"context"
	"gorm.io/gorm"
	"task5/internal/model"
	"task5/internal/repository/postgres"
)

type Repositories struct {
	UserRepo    *postgres.UserRepository
	WeatherRepo *postgres.WeatherRepository
	CityRepo    *postgres.CityRepository
}

type User interface {
	CreateUser(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id uint) (*model.User, error)
	GetAllUsers(ctx context.Context) ([]model.User, error)
	UpdateUser(ctx context.Context, user *model.User) error
	DeleteUser(ctx context.Context, id uint) error
	GetByEmail(ctx context.Context, email string) (*model.User, error)
}

type Weather interface {
	SaveWeatherHistory(ctx context.Context, history *model.WeatherHistory) error
	GetCitiesByUserID(ctx context.Context, userID uint) ([]string, error)
	GetHistoryByCity(ctx context.Context, userID uint, city string,
		limit, offset int) ([]model.WeatherHistory, error)
}

type City interface {
	ListCities(ctx context.Context, userID uint) ([]model.UserCity, error)
	AddCity(ctx context.Context, city *model.UserCity) error
	DeleteCity(ctx context.Context, userID uint, cityID uint) error
}

func NewRepositories(db *gorm.DB) *Repositories {
	userRepo := postgres.NewUserRepository(db)
	weatherRepo := postgres.NewWeatherRepository(db)
	cityRepo := postgres.NewCityRepository(db)
	return &Repositories{
		UserRepo:    userRepo,
		WeatherRepo: weatherRepo,
		CityRepo:    cityRepo,
	}
}
