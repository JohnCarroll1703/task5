package utils

import (
	"github.com/pariz/gountries"
	"strings"
)

func GetCountryCode(name string) (string, error) {
	query := gountries.New()
	normalized := strings.TrimSpace(name)
	country, err := query.FindCountryByName(normalized)
	if err != nil {
		return "", err
	}
	return country.Codes.Alpha2, nil
}
