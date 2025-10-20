package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"miniidp/internal/config"
	"miniidp/internal/jwtkm"
	"miniidp/internal/store"
	"miniidp/internal/tokens"
)

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Login(km *jwtkm.KeyManager, cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req loginReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}

		user, ok := store.FindUser(req.Email, req.Password)
		if !ok {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}

		access, err := tokens.NewAccessToken(km, user.ID, cfg.AccessTTL)
		if err != nil {
			log.Println("error generating access token:", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		refresh, err := tokens.NewRefreshToken(km, user.ID, cfg.RefreshTTL)
		if err != nil {
			log.Println("error generating refresh token:", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		store.SaveSession(user.ID, refresh)

		http.SetCookie(w, &http.Cookie{
			Name:     "refresh_token",
			Value:    refresh,
			Path:     "/",
			HttpOnly: true,
			SameSite: http.SameSiteStrictMode,
			MaxAge:   int(cfg.RefreshTTL.Seconds()),
		})

		setJSON(w)
		json.NewEncoder(w).Encode(map[string]any{
			"access_token": access,
			"expires_in":   int(cfg.AccessTTL.Seconds()),
			"user":         user,
		})
	}
}

func Refresh(km *jwtkm.KeyManager, cfg config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("refresh_token")
		if err != nil {
			http.Error(w, "missing refresh cookie", http.StatusUnauthorized)
			return
		}
		_, valid := store.ValidateSession(cookie.Value)
		if !valid {
			http.Error(w, "invalid session", http.StatusUnauthorized)
			return
		}

		claims, err := tokens.ParseAndValidate(km, cookie.Value)
		if err != nil || claims.Type != "refresh" {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		access, err := tokens.NewAccessToken(km, claims.Subject, cfg.AccessTTL)
		if err != nil {
			log.Println("error generating access token on refresh:", err)
			http.Error(w, "error issuing token", http.StatusInternalServerError)
			return
		}

		setJSON(w)
		json.NewEncoder(w).Encode(map[string]any{
			"access_token": access,
			"expires_in":   int(cfg.AccessTTL.Seconds()),
			"refreshed_at": time.Now(),
		})
	}
}

// MeHandler devuelve la información del usuario autenticado usando el access_token
func MeHandler(km *jwtkm.KeyManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			http.Error(w, "missing Authorization header", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(auth, "Bearer ")
		claims, err := tokens.ParseAndValidate(km, token)
		if err != nil || claims.Type != "access" {
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		user, ok := store.FindUserByID(claims.Subject)
		if !ok {
			http.Error(w, "user not found", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(user)
	}
}
