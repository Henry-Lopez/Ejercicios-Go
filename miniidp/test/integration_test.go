package test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"miniidp/internal/config"
	"miniidp/internal/httpserver"
	"miniidp/internal/jwtkm"
)

func TestFullLoginFlow(t *testing.T) {
	cfg := config.FromEnv()
	logger := newNoopLogger()
	km, err := jwtkm.NewKeyManager(logger, time.Hour)
	require.NoError(t, err)
	defer km.Close()

	srv := httpserver.NewRouter(logger, cfg, km)

	// --- LOGIN ---
	body := map[string]string{"email": "demo@miniidp.local", "password": "demo123"}
	req := newJSONRequest("POST", "/login", body)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	require.Equal(t, 200, rec.Code)
	require.Contains(t, rec.Body.String(), "access_token")

	// Leer cookie refresh_token
	cookies := rec.Result().Cookies()
	require.NotEmpty(t, cookies)
	var refreshCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "refresh_token" {
			refreshCookie = c
		}
	}
	require.NotNil(t, refreshCookie)

	// --- REFRESH ---
	req2 := httptest.NewRequest("POST", "/refresh", nil)
	req2.AddCookie(refreshCookie)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)

	require.Equal(t, 200, rec2.Code)
	require.Contains(t, rec2.Body.String(), "access_token")

	// --- JWKS ---
	req3 := httptest.NewRequest("GET", "/jwks", nil)
	rec3 := httptest.NewRecorder()
	srv.ServeHTTP(rec3, req3)
	require.Equal(t, 200, rec3.Code)
	require.Contains(t, rec3.Body.String(), "keys")

	// --- HEALTH ---
	req4 := httptest.NewRequest("GET", "/healthz", nil)
	rec4 := httptest.NewRecorder()
	srv.ServeHTTP(rec4, req4)
	require.Equal(t, 200, rec4.Code)
}
