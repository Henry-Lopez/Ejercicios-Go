package test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	
	"miniidp/internal/handlers"
	"miniidp/internal/jwtkm"
)

// TestHealth comprueba que /healthz responda OK.
func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/healthz", nil)

	handlers.Health(rec, req)

	require.Equal(t, 200, rec.Code)

	var resp map[string]string
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Equal(t, "ok", resp["status"])
}

// TestJWKS verifica que el JWKS contenga claves.
func TestJWKS(t *testing.T) {
	logger := newNoopLogger()
	km, err := jwtkm.NewKeyManager(logger, time.Hour)
	require.NoError(t, err)
	defer km.Close()

	handler := handlers.JWKS(km)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/jwks", nil)

	handler.ServeHTTP(rec, req)

	require.Equal(t, 200, rec.Code)
	require.Contains(t, rec.Body.String(), "keys")
}
