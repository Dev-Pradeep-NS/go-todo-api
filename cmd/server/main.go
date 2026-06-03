// Command server is the entry point for the todo REST API.
// It loads configuration, connects to PostgreSQL, wires handler → service → repository
// layers, registers routes on an http.ServeMux, and serves requests behind global middleware.
package main

import (
	"log/slog"
	"net/http"

	"github.com/Dev-Pradeep-NS/todo-api/internal/config"
	"github.com/Dev-Pradeep-NS/todo-api/internal/handler"
	"github.com/Dev-Pradeep-NS/todo-api/internal/middleware"
	"github.com/Dev-Pradeep-NS/todo-api/internal/repository"
	"github.com/Dev-Pradeep-NS/todo-api/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("Unable to load the config variables", "error", err)
		return
	}

	db, err := cfg.Database.Connect()
	if err != nil {
		slog.Error("unable to connect to the database", "error", err)
		return
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userSvc, cfg.JWTSecret)

	todoRepo := repository.NewTodoRepository(db)
	todoSvc := service.NewTodoService(todoRepo)
	todoHandler := handler.NewTodoHandler(todoSvc)

	requireAuth := middleware.RequireAuth(cfg.JWTSecret)

	mux := http.NewServeMux()
	mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello this is from the server"))
	}))

	mux.Handle("POST /register", http.HandlerFunc(userHandler.Register))
	mux.Handle("POST /login", http.HandlerFunc(userHandler.Login))

	mux.Handle("POST /todos", requireAuth(http.HandlerFunc(todoHandler.CreateTodo)))
	mux.Handle("GET /todos", requireAuth(http.HandlerFunc(todoHandler.GetAllTodos)))
	mux.Handle("GET /todos/{id}", requireAuth(http.HandlerFunc(todoHandler.GetTodo)))
	mux.Handle("PUT /todos/{id}", requireAuth(http.HandlerFunc(todoHandler.UpdateTodo)))
	mux.Handle("DELETE /todos/{id}", requireAuth(http.HandlerFunc(todoHandler.DeleteTodo)))

	rootHandler := middleware.Chain(
		middleware.Recovery,
		middleware.Logging,
		middleware.CORS(cfg.CORS),
	)(mux)

	addr := ":" + cfg.ServerPort
	slog.Info("server starting", "addr", addr)
	if err := http.ListenAndServe(addr, rootHandler); err != nil {
		slog.Error("Error starting the server", "error", err)
		return
	}
}
