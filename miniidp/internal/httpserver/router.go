package httpserver

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"
	"github.com/gorilla/csrf"

	"miniidp/internal/config"
	"miniidp/internal/handlers"
	"miniidp/internal/jwtkm"
	"miniidp/internal/middleware" // ✅ agrega esta línea
	"miniidp/internal/mw"
)

// NewRouter configura el router principal con middlewares y endpoints.
func NewRouter(log *slog.Logger, cfg config.Config, km *jwtkm.KeyManager) http.Handler {
	r := chi.NewRouter()

	// --- MIDDLEWARES GLOBALES ---
	r.Use(mw.Recoverer)
	r.Use(mw.Logger(log))
	r.Use(httprate.Limit(cfg.RateMax, cfg.RateWindow))
	r.Use(CORS(cfg.AllowedOrigins))

	// --- CSRF opcional ---
	// Desactivable con DISABLE_CSRF=1 (útil para tests o desarrollo local)
	if os.Getenv("DISABLE_CSRF") != "1" {
		r.Use(csrf.Protect(cfg.CSRFAuthKey, csrf.Secure(false)))
		log.Info("CSRF protection enabled")
	} else {
		log.Warn("CSRF protection DISABLED (dev/test mode)")
	}

	// --- ENDPOINTS ---
	r.Get("/healthz", handlers.Health)
	r.Get("/jwks", handlers.JWKS(km))
	r.Post("/login", handlers.Login(km, cfg))
	r.Post("/refresh", handlers.Refresh(km, cfg))
	
	// --- ENDPOINTS PROTEGIDOS ---
	r.Group(func(protected chi.Router) {
		protected.Use(func(next http.Handler) http.Handler {
			return middleware.AuthMiddleware(km, func(w http.ResponseWriter, r *http.Request) {
				next.ServeHTTP(w, r)
			})
		})

		protected.Get("/me", handlers.MeHandler(km))
	})

	return r
}
