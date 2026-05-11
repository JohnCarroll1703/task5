package v1

import (
	"encoding/json"
	"net/http"
	"task5/internal/schema"
)

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var input schema.LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if input.Email == "" || input.Password == "" {
		h.respondWithError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	token, err := h.service.AuthService.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		h.respondWithError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	WriteJSON(w, http.StatusOK, schema.LoginResponse{
		AccessToken: token,
	})
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var input schema.CreateUserRequest // Твоя структура с Email, Name, Password, Role

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		h.respondWithError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if input.Password == "" || len(input.Password) < 6 {
		h.respondWithError(w, http.StatusBadRequest, "password too short")
		return
	}

	err := h.service.UserService.CreateUser(r.Context(), input)
	if err != nil {
		h.respondWithError(w, http.StatusInternalServerError, "failed to register user")
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]string{"status": "registered"})
}
