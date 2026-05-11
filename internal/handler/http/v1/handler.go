package v1

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"log"
	"net/http"
	"strconv"
	"task5/internal/auth"
	midd "task5/internal/middleware"
	"task5/internal/service"
)

type Handler struct {
	service    *service.Services
	validate   *validator.Validate
	jwtService *auth.JWTService
}

func NewHandler(service *service.Services, jwt *auth.JWTService) *Handler {
	return &Handler{
		service:    service,
		validate:   validator.New(),
		jwtService: jwt,
	}
}

func (h *Handler) InitRouter(r chi.Router) {
	r.Use(middleware.Logger) // Общий логгер

	r.Get("/health", h.HealthCheck)

	// 1. Публичные маршруты (Auth)
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", h.Register) // Твой CreateUser, но под именем Register
		r.Post("/login", h.Login)
	})

	r.Group(func(r chi.Router) {
		r.Use(midd.AuthMiddleware(h.jwtService))

		r.Get("/users/me", h.GetMe)

		h.initWeatherRoutes(r)
		h.initCityRoutes(r)

		r.Group(func(r chi.Router) {
			r.Use(midd.RequireRole("admin"))

			r.Route("/users", func(r chi.Router) {
				r.Get("/", h.GetAllUsers)
				r.Get("/{id}", h.GetUserByID)
				r.Delete("/{id}", h.DeleteUser)
			})
		})
	})
}

func (h *Handler) GetWeatherByCountry(w http.ResponseWriter, r *http.Request) {
	country := chi.URLParam(r, "country")

	limit := 10
	offset := 0

	if l := r.URL.Query().Get("limit"); l != "" {
		if val, err := strconv.Atoi(l); err == nil {
			limit = val
		}
	}

	if o := r.URL.Query().Get("offset"); o != "" {
		if val, err := strconv.Atoi(o); err == nil {
			offset = val
		}
	}

	if limit <= 0 || limit >= 20 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	data, err := h.service.WeatherService.GetWeatherByCountry(country, limit, offset)
	if err != nil {
		log.Println("ERROR:", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	WriteJSON(w, http.StatusOK, data)
}

func (h *Handler) GetWeatherByCity(w http.ResponseWriter, r *http.Request) {
	city := chi.URLParam(r, "city")

	data, err := h.service.WeatherService.GetWeatherByCity(city)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	WriteJSON(w, http.StatusOK, data)
}

func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(data)
}
func (h *Handler) respondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func (h *Handler) respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}
