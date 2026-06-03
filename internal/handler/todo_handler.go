package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Dev-Pradeep-NS/todo-api/internal/middleware"
	"github.com/Dev-Pradeep-NS/todo-api/internal/models"
	"github.com/Dev-Pradeep-NS/todo-api/internal/service"
	"github.com/Dev-Pradeep-NS/todo-api/internal/utils"
)

// TodoHandler exposes CRUD endpoints for todos owned by the authenticated user.
type TodoHandler struct {
	todoService *service.TodoService
}

// NewTodoHandler wires the todo service.
func NewTodoHandler(todoService *service.TodoService) *TodoHandler {
	return &TodoHandler{
		todoService: todoService,
	}
}

func userIDFromContext(r *http.Request) (uint, bool) {
	return middleware.UserIDFromContext(r.Context())
}

// CreateTodo stores a new todo for the user from the JWT context.
func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	var todo models.Todo
	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	todo.UserID = userID
	if err := h.todoService.CreateTodoService(todo.UserID, &todo); err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			utils.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	utils.WriteJSON(w, http.StatusCreated, todo)
}

// GetAllTodos returns every todo belonging to the authenticated user.
func (h *TodoHandler) GetAllTodos(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	todos, err := h.todoService.GetTodosService(userID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			utils.WriteError(w, http.StatusNotFound, "no todos found")
		default:
			utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	utils.WriteJSON(w, http.StatusOK, todos)
}

// GetTodo returns one todo by path id when it belongs to the authenticated user.
func (h *TodoHandler) GetTodo(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid todo id")
		return
	}

	todo, err := h.todoService.GetTodoService(userID, uint(id))
	if err != nil {
		switch {
		case errors.Is(err, service.ErrForbidden):
			utils.WriteError(w, http.StatusForbidden, "you are not authorized to access this todo")
		case errors.Is(err, service.ErrNotFound):
			utils.WriteError(w, http.StatusNotFound, "todo not found")
		default:
			utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	utils.WriteJSON(w, http.StatusOK, todo)
}

// UpdateTodo replaces title, description, and completed for a todo owned by the user.
func (h *TodoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid todo id")
		return
	}

	var todo models.Todo
	if err := json.NewDecoder(r.Body).Decode(&todo); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	todo.ID = uint(id)
	todo.UserID = userID
	updatedTodo, err := h.todoService.UpdateTodoService(todo.UserID, &todo)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidInput):
			utils.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	utils.WriteJSON(w, http.StatusOK, updatedTodo)
}

// DeleteTodo removes a todo by path id when it belongs to the authenticated user.
func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "invalid token")
		return
	}

	id, err := strconv.ParseUint(r.PathValue("id"), 10, 32)
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid todo id")
		return
	}

	if err := h.todoService.DeleteTodoService(uint(id), userID); err != nil {
		switch {
		case errors.Is(err, service.ErrNotFound):
			utils.WriteError(w, http.StatusNotFound, "todo not found")
		default:
			utils.WriteError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	utils.WriteJSON(w, http.StatusOK, "todo deleted successfully")
}
