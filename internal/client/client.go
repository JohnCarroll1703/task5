package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"task5/internal/config"
	"task5/internal/schema"
)

type WeatherClient struct {
	httpClient *http.Client
	config     *config.Config
}

func NewWeatherClient(http *http.Client, cfg *config.Config) *WeatherClient {
	return &WeatherClient{
		httpClient: http,
		config:     cfg,
	}
}

func (c *WeatherClient) GetCurrentWeather(ctx context.Context, lat, lon float64) (
	*schema.CurrentWeather, error) {
	var result struct {
		CurrentWeather schema.CurrentWeather `json:"current_weather"`
	}

	u, err := url.Parse(c.config.WeatherApiURL)
	if err != nil {
		return &schema.CurrentWeather{}, err
	}

	q := u.Query()
	q.Set("latitude", fmt.Sprintf("%.4f", lat))
	q.Set("longitude", fmt.Sprintf("%.4f", lon))
	q.Set("current_weather", "true")
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return &schema.CurrentWeather{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return &schema.CurrentWeather{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &schema.CurrentWeather{}, fmt.Errorf("external api returned %s", resp.Status)
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &schema.CurrentWeather{}, err
	}

	return &result.CurrentWeather, nil
}

func (c *WeatherClient) FetchCityByName(ctx context.Context, city string) (
	[]schema.City, error) {
	url := fmt.Sprintf(
		"https://geodb-free-service.wirefreethought.com/v1/geo/cities?namePrefix=%s",
		city)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data struct {
		Data []struct {
			Name      string  `json:"name"`
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
			Country   string  `json:"country"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	if len(data.Data) == 0 {
		return nil, fmt.Errorf("city not found")
	}

	var cities []schema.City

	for _, c := range data.Data {
		cities = append(cities, schema.City{
			Name:    c.Name,
			Lat:     c.Latitude,
			Lon:     c.Longitude,
			Country: c.Country,
		})
	}

	return cities, nil
}

func (c *WeatherClient) FetchCities(ctx context.Context, country string, limit, offset int) ([]schema.City, error) {
	url := fmt.Sprintf(
		"https://geodb-free-service.wirefreethought.com/v1/geo/countries/%s/places?types=CITY&limit=%d&offset=%d",
		country, limit, offset,
	)

	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("external api returned %s", resp.Status)
	}

	var data schema.GeoResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	var cities []schema.City
	for _, r := range data.Data {
		cities = append(cities, schema.City{
			Name: r.Name,
			Lat:  r.Latitude,
			Lon:  r.Longitude,
		})
	}

	return cities, nil
}
