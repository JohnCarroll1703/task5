package service

import (
	"context"
	"fmt"
	"github.com/patrickmn/go-cache"
	"golang.org/x/sync/errgroup"
	"sort"
	"sync"
	"task5/internal/client"
	"task5/internal/config"
	"task5/internal/model"
	"task5/internal/repository"
	"task5/internal/schema"
	"task5/pkg/utils"
	"time"
)

type WeatherService struct {
	repo   *repository.Repositories
	client WeatherClient
	cfg    *config.Config
	cache  *cache.Cache
}

func NewWeatherService(
	repo *repository.Repositories,
	clt *client.WeatherClient,
	cfg *config.Config) *WeatherService {
	return &WeatherService{
		repo:   repo,
		client: clt,
		cfg:    cfg,
		cache:  cache.New(15*time.Minute, 30*time.Minute),
	}
}

func (s *WeatherService) GetWeather(ctx context.Context, lat, lon float64) (*schema.WeatherResult, error) {

	resp, err := s.client.GetCurrentWeather(ctx, lat, lon)
	if err != nil {
		return nil, fmt.Errorf("get current weather: %w", err)
	}

	return &schema.WeatherResult{
		Latitude:    lat,
		Longitude:   lon,
		Temperature: resp.Temperature,
		WindSpeed:   resp.WindSpeed,
		WeatherCode: resp.Weathercode,
		Time:        resp.Time,
		Description: mapWeatherCode(resp.Weathercode),
	}, nil
}

func (s *WeatherService) GetWeatherByCity(city string) ([]schema.WeatherResult, error) {
	cities, err := s.client.FetchCityByName(context.Background(), city)
	if err != nil {
		return nil, fmt.Errorf("fetch city: %w", err)
	}

	var results []schema.WeatherResult

	for _, c := range cities {
		resp, err := s.GetWeather(context.Background(), c.Lat, c.Lon)
		if err != nil {
			continue
		}

		results = append(results, schema.WeatherResult{
			CityName:    c.Name,
			Country:     c.Country,
			Latitude:    c.Lat,
			Longitude:   c.Lon,
			Temperature: resp.Temperature,
			WindSpeed:   resp.WindSpeed,
			WeatherCode: resp.WeatherCode,
			Time:        resp.Time,
			Description: mapWeatherCode(resp.WeatherCode),
			Clothing:    getClothingRecommendation(resp.Temperature),
		})
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no weather data for city %s", city)
	}

	return results, nil
}

func (s *WeatherService) GetWeatherByCountry(country string, limit, offset int) ([]schema.WeatherResult, error) {
	code, err := utils.GetCountryCode(country)
	if err != nil {
		return nil, fmt.Errorf("get country code: %w", err)
	}

	cities, err := s.client.FetchCities(context.Background(), code, limit, offset)
	if err != nil {
		return nil, err
	}

	if len(cities) == 0 {
		return nil, fmt.Errorf("no cities found for country %s", country)
	}

	var results []schema.WeatherResult
	for _, city := range cities {
		resp, err := s.client.GetCurrentWeather(context.Background(), city.Lat,
			city.Lon)
		if err != nil {
			continue
		}

		results = append(results, schema.WeatherResult{
			CityName:    city.Name,
			Country:     country,
			Latitude:    city.Lat,
			Longitude:   city.Lon,
			Temperature: resp.Temperature,
			WindSpeed:   resp.WindSpeed,
			WeatherCode: resp.Weathercode,
			Time:        resp.Time,
			Description: mapWeatherCode(resp.Weathercode),
			Clothing:    getClothingRecommendation(resp.Temperature),
		})
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("failed to fetch weather for country %s", country)
	}

	return results, nil
}

func (s *WeatherService) GetTopCities(country string) ([]schema.WeatherResult, error) {
	cities, err := s.GetWeatherByCountry(country, 10, 0)
	if err != nil {
		return nil, err
	}

	sort.Slice(cities, func(i, j int) bool {
		return cities[i].Temperature > cities[j].Temperature
	})

	if len(cities) > 3 {
		cities = cities[:3]
	}

	return cities, nil
}

func (s *WeatherService) GetUserWeather(ctx context.Context, userId uint) ([]schema.CurrentWeather, error) {
	cityNames, err := s.repo.WeatherRepo.GetCitiesByUserID(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("get cities by user id %w", err)
	}

	if len(cityNames) == 0 {
		return []schema.CurrentWeather{}, nil
	}

	g, gCtx := errgroup.WithContext(ctx)
	results := make([]schema.CurrentWeather, len(cityNames))
	var mu sync.Mutex

	for i, name := range cityNames {
		i, name := i, name
		g.Go(func() error {
			cities, err := s.client.FetchCityByName(gCtx, name)
			if err != nil || len(cities) == 0 {
				return fmt.Errorf("city %s not found", name)
			}
			city := cities[0]

			weather, err := s.client.GetCurrentWeather(gCtx, city.Lat, city.Lon)
			if err != nil {
				return fmt.Errorf("error during %s weather retrieval", name)
			}

			t, parseErr := time.Parse("2006-01-02T15:04", weather.Time)
			if parseErr == nil {
				weather.Time = t.Add(5 * time.Hour).Format("2006-01-02T15:04")
			}

			desc := WeatherCodeToDescriptionEng(weather.Weathercode)
			weather.Description = desc

			now := time.Now()
			history := &model.WeatherHistory{
				UserID:      userId,
				City:        name,
				Temperature: weather.Temperature,
				Description: desc,
				RequestedAt: now.In(time.FixedZone("UTC+5", 5*3600)),
			}

			if err := s.repo.WeatherRepo.SaveWeatherHistory(gCtx, history); err != nil {
				fmt.Printf("logging error: failed to save history for %s: %v\n", name, err)
			}

			mu.Lock()
			results[i] = *weather
			mu.Unlock()

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return results, nil
}

func (s *WeatherService) GetWeatherHistory(ctx context.Context, userID uint, city string,
	limit, offset int) (*schema.WeatherHistoryResponse, error) {

	cacheKey := fmt.Sprintf("hist:%d:%s:%d:%d", userID, city, limit, offset)
	if city != "" {
		if val, found := s.cache.Get(cacheKey); found {
			return val.(*schema.WeatherHistoryResponse), nil
		}
	}

	histories, err := s.repo.WeatherRepo.GetHistoryByCity(ctx, userID, city, limit, offset)
	if err != nil {
		return nil, err
	}

	items := make([]schema.WeatherHistoryItem, len(histories))
	for i, h := range histories {
		items[i] = schema.WeatherHistoryItem{
			City:        h.City,
			Temperature: h.Temperature,
			Description: h.Description,
			RequestedAt: h.RequestedAt,
		}
	}

	res := &schema.WeatherHistoryResponse{
		UserID:  userID,
		City:    city,
		History: items,
	}

	s.cache.Set(cacheKey, res, 5*time.Minute)

	return res, nil
}

func mapWeatherCode(code int) string {
	switch code {
	case 0:
		return "Ясно"
	case 1, 2, 3:
		return "Переменная облачность"
	case 45, 48:
		return "Туман"
	case 51, 53, 55:
		return "Морось"
	case 61, 63, 65:
		return "Дождь"
	case 71, 73, 75:
		return "Снег"
	case 95:
		return "Гроза"
	default:
		return "Неизвестно"
	}
}

func WeatherCodeToDescriptionEng(code int) string {
	switch code {
	case 0:
		return "Clear sky"
	case 1, 2, 3:
		return "Mainly clear, partly cloudy, and overcast"
	case 45, 48:
		return "Fog"
	case 51, 53, 55:
		return "Drizzle"
	case 61, 63, 65:
		return "Rain"
	case 71, 73, 75:
		return "Snow fall"
	case 95:
		return "Thunderstorm"
	default:
		return "Unknown"
	}
}

func getClothingRecommendation(temp float64) string {
	if temp <= 5 {
		return "тёплая одежда"
	} else if temp <= 15 {
		return "куртка"
	}
	return "лёгкая одежда"
}
