package middleware

import (
	"net/http"
	"strings"

	"miniidp/internal/jwtkm"
	"miniidp/internal/tokens"
)

// AuthMiddleware protege rutas verificando el token JWT
func AuthMiddleware(km *jwtkm.KeyManager, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "missing Authorization header", http.StatusUnauthorized)
			return
		}

		// Espera formato: "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			http.Error(w, "invalid authorization format", http.StatusUnauthorized)
			return
		}

		token := parts[1]
		claims, err := tokens.ParseAndValidate(km, token)
		if err != nil {
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		// Guarda el ID del usuario en el contexto (opcional)
		r.Header.Set("X-User-ID", claims.Subject)

		next.ServeHTTP(w, r)
	}
}
