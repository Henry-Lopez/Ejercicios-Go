package mw

import (
	"log/slog"
	"net/http"
)

// Recoverer captura panics y responde 500.
func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				// Si tu logger está disponible globalmente, cámbialo aquí.
				slog.Default().Error("panic recovered", "err", rec)
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
