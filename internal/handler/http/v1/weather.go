package v1

import (
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
	htp "task5/internal/handler/http"
)

func (h *Handler) initWeatherRoutes(r chi.Router) {
	r.Route("/weather", func(r chi.Router) {
		r.Get("/", h.GetUserWeather)
		r.Get("/history", h.GetWeatherHistory)
	})
}

// GetWeatherHistory godoc
// @Summary      Get weather history
// @Description  Returns paginated weather history for the authorized user
// @Tags         weather
// @Produce      json
// @Security     BearerAuth
// @Param        city    query   string  false  "City name (optional, default 'all')"
// @Param        limit   query   int     false  "Records limit (default 10)"
// @Param        offset  query   int     false  "Offset for pagination"
// @Success      200     {object} schema.WeatherHistoryResponse
// @Failure      401     {object}  map[string]string "Unauthorized"
// @Router       /weather/history [get]
func (h *Handler) GetWeatherHistory(w http.ResponseWriter, r *http.Request) {
	userCtx, err := htp.UserFromContext(r.Context())
	if err != nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	query := r.URL.Query()
	city := query.Get("city")
	if city == "" {
		city = "all"
	}

	limit, _ := strconv.Atoi(query.Get("limit"))
	if limit <= 0 {
		limit = 10
	}

	offset, _ := strconv.Atoi(query.Get("offset"))
	if offset < 0 {
		offset = 0
	}

	history, err := h.service.WeatherService.GetWeatherHistory(r.Context(), uint(userCtx.ID), city, limit, offset)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to retrieve weather history")
		return
	}

	WriteJSON(w, http.StatusOK, history)
}

// GetUserWeather godoc
// @Summary      Get current weather for user cities
// @Description  Fetches actual weather data for all cities tracked by the current authorized user
// @Tags         weather
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   schema.CurrentWeather
// @Failure      401  {object}  map[string]string "Unauthorized"
// @Failure      500  {object}  map[string]string "Internal Server Error"
// @Router       /weather [get]
func (h *Handler) GetUserWeather(w http.ResponseWriter, r *http.Request) {
	userCtx, err := htp.UserFromContext(r.Context())
	if err != nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	weatherData, err := h.service.WeatherService.GetUserWeather(r.Context(), uint(userCtx.ID))
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	WriteJSON(w, http.StatusOK, weatherData)
}
