package middleware

import (
	"log/slog"
	"net/http"

	"github.com/Dev-Pradeep-NS/todo-api/internal/utils"
)

// Recovery catches panics in downstream handlers and responds with HTTP 500.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				slog.Error("panic recovered", "error", v, "path", r.URL.Path)
				utils.WriteError(w, http.StatusInternalServerError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
