// Package handler translates HTTP requests into service calls and JSON responses.
package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Dev-Pradeep-NS/todo-api/internal/auth"
	"github.com/Dev-Pradeep-NS/todo-api/internal/models"
	"github.com/Dev-Pradeep-NS/todo-api/internal/service"
	"github.com/Dev-Pradeep-NS/todo-api/internal/utils"
)

// UserHandler exposes registration and login endpoints.
type UserHandler struct {
	userService *service.UserService
	jwtSecret   string
}

// NewUserHandler wires the user service and JWT secret used after login.
func NewUserHandler(userService *service.UserService, jwtSecret string) *UserHandler {
	return &UserHandler{
		userService: userService,
		jwtSecret:   jwtSecret,
	}
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string       `json:"token"`
	User  *models.User `json:"user"`
}

// Register creates a new user account from JSON body fields name, email, and password.
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}
	created, err := h.userService.RegisterService(user)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrEmailAlreadyExists):
			utils.WriteError(w, http.StatusConflict, err.Error())
		case errors.Is(err, service.ErrInvalidInput):
			utils.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			slog.Error("register failed", "error", err)
			utils.WriteError(w, http.StatusInternalServerError, "registration failed")
		}
		return
	}

	utils.WriteJSON(w, http.StatusCreated, created)
}

// Login authenticates credentials and returns a JWT plus the user profile (no password).
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	loggedIn, err := h.userService.LoginService(&models.User{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			utils.WriteError(w, http.StatusUnauthorized, err.Error())
			return
		}
		slog.Error("login failed", "error", err)
		utils.WriteError(w, http.StatusInternalServerError, "login failed")
		return
	}

	token, err := auth.GenerateToken(loggedIn, h.jwtSecret)
	if err != nil {
		slog.Error("token generation failed", "error", err)
		utils.WriteError(w, http.StatusInternalServerError, "login failed")
		return
	}

	utils.WriteJSON(w, http.StatusOK, loginResponse{
		Token: token,
		User:  loggedIn,
	})
}
