package v1

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
	htp "task5/internal/handler/http"
)

func (h *Handler) initCityRoutes(r chi.Router) {
	r.Route("/cities", func(r chi.Router) {
		r.Post("/", h.AddCity)
		r.Get("/", h.ListUserCities)
		r.Delete("/{city_id}", h.DeleteUserCity)
	})
}

func (h *Handler) GetTopCities(w http.ResponseWriter, r *http.Request) {
	country := chi.URLParam(r, "country")
	data, err := h.service.WeatherService.GetTopCities(country)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	WriteJSON(w, http.StatusOK, data)
}

func (h *Handler) AddCity(w http.ResponseWriter, r *http.Request) {
	userCtx, err := htp.UserFromContext(r.Context())
	if err != nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req struct {
		City string `json:"city" validate:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid body")
		return
	}

	if err := h.service.CityService.AddCityToUser(r.Context(), uint(userCtx.ID), req.City); err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	WriteJSON(w, http.StatusCreated,
		map[string]string{"message": "city added successfully"})
}

func (h *Handler) DeleteUserCity(w http.ResponseWriter, r *http.Request) {
	userCtx, err := htp.UserFromContext(r.Context())
	if err != nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	cityID, _ := strconv.Atoi(chi.URLParam(r, "city_id"))

	if err := h.service.CityService.RemoveCityFromUser(r.Context(), uint(userCtx.ID), uint(cityID)); err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to delete city")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListUserCities(w http.ResponseWriter, r *http.Request) {
	userCtx, err := htp.UserFromContext(r.Context())
	if err != nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	cities, err := h.service.CityService.GetUserCities(r.Context(), uint(userCtx.ID))
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}

	WriteJSON(w, http.StatusOK, cities)
}
