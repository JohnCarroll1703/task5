package service

import (
	"context"
	"task5/internal/auth"
	"task5/internal/client"
	"task5/internal/config"
	"task5/internal/model"
	"task5/internal/repository"
	"task5/internal/schema"
)

type WeatherClient interface {
	GetCurrentWeather(ctx context.Context, lat, lon float64) (*schema.CurrentWeather, error)
	FetchCities(ctx context.Context, country string, limit, offset int) ([]schema.City, error)
	FetchCityByName(ctx context.Context, city string) ([]schema.City, error)
}

type User interface {
	CreateUser(ctx context.Context, user schema.CreateUserRequest) error
	GetByID(ctx context.Context, id uint) (*model.User, error)
	GetAllUsers(ctx context.Context) ([]schema.UserResponse, error)
	UpdateUser(ctx context.Context, id uint, req schema.UpdateUserRequest) (schema.UpdateUserResponse, error)
	DeleteUser(ctx context.Context, id uint) error
}

type Weather interface {
	GetUserWeather(ctx context.Context, userId uint) ([]schema.CurrentWeather, error)
	GetWeatherHistory(ctx context.Context, userID uint, city string,
		limit, offset int) (
		*schema.WeatherHistoryResponse, error)
}

type City interface {
	AddCityToUser(ctx context.Context, userId uint, city string) error
	RemoveCityFromUser(ctx context.Context, userId uint, cityID uint) error
	GetUserCities(ctx context.Context, userID uint) ([]string, error)
}

type Services struct {
	repo           *repository.Repositories
	WeatherService *WeatherService
	UserService    *UserService
	CityService    *CityService
	AuthService    *AuthService
}

func NewServices(repo *repository.Repositories,
	clt *client.WeatherClient,
	cfg *config.Config,
	jwt *auth.JWTService) *Services {
	return &Services{
		WeatherService: NewWeatherService(repo, clt, cfg),
		UserService:    NewUserService(repo, cfg),
		CityService:    NewCityService(repo, clt, cfg),
		AuthService:    NewAuthService(repo, jwt),
	}
}
