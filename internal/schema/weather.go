package schema

import "time"

type CurrentWeather struct {
	Temperature float64 `json:"temperature"`
	WindSpeed   float64 `json:"windspeed"`
	Weathercode int     `json:"weathercode"`
	Time        string  `json:"time"`
	Description string  `json:"description"`
}

type WeatherResult struct {
	CityName    string  `json:"name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Temperature float64 `json:"temperature"`
	WindSpeed   float64 `json:"wind_speed"`
	WeatherCode int     `json:"weather_code"`
	Time        string  `json:"time"`
	Description string  `json:"description"`
	Country     string  `json:"country"`
	Clothing    string  `json:"clothing"`
}

type WeatherHistoryResponse struct {
	UserID  uint                 `json:"user_id" example:"2"`
	City    string               `json:"city" example:"Almaty"`
	History []WeatherHistoryItem `json:"history"`
}

type WeatherHistoryItem struct {
	City        string    `json:"city" example:"Almaty"`
	Temperature float64   `json:"temperature" example:"15.5"`
	Description string    `json:"description" example:"Cloudy"`
	RequestedAt time.Time `json:"requested_at" example:"2026-04-25T21:45:14Z"`
}
