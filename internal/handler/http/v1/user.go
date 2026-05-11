package v1

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
	"strconv"
	htp "task5/internal/handler/http"
	"task5/internal/schema"
)

func (h *Handler) initUserRoutes(r chi.Router) {
	r.Route("/user", func(r chi.Router) {
		r.Post("/", h.CreateUser)
		r.Get("/{id}", h.GetUserByID)
		r.Get("/", h.GetAllUsers)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetUserByID)
			r.Put("/", h.UpdateUser)
			r.Delete("/", h.DeleteUser)
			r.Get("/weather", h.GetUserWeather)
			r.Get("/weather/history", h.GetWeatherHistory)

			r.Route("/cities", func(r chi.Router) {
				r.Post("/", h.AddCity)
				r.Get("/", h.ListUserCities)
				r.Delete("/{city_id}", h.DeleteUserCity)
			})
		})
	})
}

// CreateUser godoc
// @Summary      Create a new user
// @Tags         users
// @Accept       json
// @Produce      plain
// @Param        request body schema.CreateUserRequest true "User Info"
// @Success      201  {string}  string "User created successfully!"
// @Router       /users [post]
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req schema.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := h.validate.Struct(req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "validation failed: "+err.Error())
		return
	}

	ctx := r.Context()
	if err := h.service.UserService.CreateUser(ctx, req); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("User created successfully!"))
}

// GetUserByID godoc
// @Summary      Get user by ID
// @Tags         users
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  schema.UserResponse
// @Failure      404  {object}  map[string]string "User not found"
// @Router       /users/{id} [get]
func (h *Handler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	idParse, err := strconv.Atoi(id)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid user ID")
		return
	}

	ctx := r.Context()
	user, err := h.service.UserService.GetByID(ctx, uint(idParse))
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "database error")
		return
	}

	if user == nil {
		h.respondWithError(w, http.StatusNotFound, "user not found")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}

// GetAllUsers godoc
// @Summary      List all users
// @Tags         users
// @Produce      json
// @Success      200  {array}   schema.UserResponse
// @Router       /users [get]
func (h *Handler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	data, err := h.service.UserService.GetAllUsers(ctx)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "database error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}

// UpdateUser godoc
// @Summary      Update existing user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id      path    int  true  "User ID"
// @Param        request body    schema.UpdateUserRequest true "New user data"
// @Success      200     {object} schema.UserResponse
// @Router       /users/{id} [put]
func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, _ := strconv.Atoi(idStr)

	var req schema.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		h.respondWithError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.service.UserService.UpdateUser(r.Context(), uint(id), req)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "update failed")
		return
	}

	h.respondWithJSON(w, http.StatusOK, resp)
}

// DeleteUser godoc
// @Summary      User soft delete (it just deactivates a user)
// @Tags         users
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  map[string]string "User deleted successfully"
// @Router       /users/{id} [delete]
func (h *Handler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	if err := h.service.UserService.DeleteUser(r.Context(), uint(id)); err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "delete failed")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]string{
		"message": "user successfully deleted",
		"id":      idStr,
	})
}

func (h *Handler) GetMe(w http.ResponseWriter, r *http.Request) {
	userCtx, err := htp.UserFromContext(r.Context())
	if err != nil {
		h.respondWithError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.service.UserService.GetByID(r.Context(), uint(userCtx.ID))
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to get user")
		return
	}

	WriteJSON(w, http.StatusOK, user)
}
