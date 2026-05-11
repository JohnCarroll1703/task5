package config

import (
	"errors"
	"fmt"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"sync"
)

type Config struct {
	Port          string `envconfig:"PORT" default:"8080"`
	WeatherApiURL string `envconfig:"WEATHER_API_URL"`
	GeoDBApiURL   string `envconfig:"GEODB_API_URL"`
	Database      struct {
		PostgresDSN string `envconfig:"POSTGRES_DSN"`
	}
}

var (
	cfg  *Config
	err  error
	once sync.Once
)

func GetConfig(envfiles ...string) (*Config, error) {
	once.Do(func() {
		_ = godotenv.Load(envfiles...)
		var c Config
		if err = envconfig.Process("", &c); err != nil {
			err = fmt.Errorf("error parse config from env")
			return
		}

		cfg = &c
	})

	if cfg == nil {
		return nil, errors.New("config not initialized")
	}
	return cfg, err
}
