package testutil

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

// ValidateJWKS verifica que el JSON contenga keys.
func ValidateJWKS(t *testing.T, body []byte) {
	var jwks map[string]any
	require.NoError(t, json.Unmarshal(body, &jwks))
	keys, ok := jwks["keys"].([]any)
	require.True(t, ok, "jwks must contain 'keys'")
	require.NotEmpty(t, keys, "jwks keys cannot be empty")
}
