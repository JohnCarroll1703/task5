package schema

type GeoResponse struct {
	Data []struct {
		Name      string  `json:"name"`
		Country   string  `json:"country"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"data"`
}

type City struct {
	Name    string
	Lat     float64
	Lon     float64
	Country string
}

type CountryCities struct {
	Name        string  `json:"name"`
	CountryID   string  `json:"country_id"`
	CountryName string  `json:"country_name"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Timezone    string  `json:"timezone"`
}
