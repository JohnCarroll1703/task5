package service

import (
	"context"
	"fmt"
	"strings"
	"task5/internal/client"
	"task5/internal/config"
	"task5/internal/model"
	"task5/internal/repository"
	"task5/internal/schema"
)

type CityService struct {
	repo   *repository.Repositories
	cfg    *config.Config
	client WeatherClient
}

func NewCityService(repo *repository.Repositories, clt *client.WeatherClient, cfg *config.Config) *CityService {
	return &CityService{
		repo:   repo,
		client: clt,
		cfg:    cfg,
	}
}

func (s *CityService) AddCityToUser(ctx context.Context, userId uint, city string) error {
	user, err := s.repo.UserRepo.GetByID(ctx, userId)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	cities, err := s.client.FetchCityByName(ctx, city)
	if err != nil {
		return fmt.Errorf("city service error: %w", err)
	}

	var foundCity *schema.City
	for _, c := range cities {
		if strings.EqualFold(c.Name, city) {
			foundCity = &c
			break
		}
	}

	if foundCity == nil {
		foundCity = &cities[0]
		fmt.Printf("Warning: exact match for %s not found, using %s instead\n", city, foundCity.Name)
	}

	return s.repo.CityRepo.AddCity(ctx, &model.UserCity{
		UserID:   user.ID,
		CityName: foundCity.Name,
	})
}

func (s *CityService) GetUserCities(ctx context.Context, userID uint) ([]schema.CityResponse, error) {
	cities, err := s.repo.CityRepo.ListCities(ctx, userID)
	if err != nil {
		return nil, err
	}

	var resp []schema.CityResponse
	for _, c := range cities {
		resp = append(resp, schema.CityResponse{
			ID:   c.ID,
			Name: c.CityName,
		})
	}
	return resp, nil
}

func (s *CityService) RemoveCityFromUser(ctx context.Context, userId uint, cityID uint) error {
	return s.repo.CityRepo.DeleteCity(ctx, userId, cityID)
}
