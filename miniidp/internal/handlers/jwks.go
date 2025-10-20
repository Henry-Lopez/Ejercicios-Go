package handlers

import (
	"encoding/json"
	"net/http"

	"miniidp/internal/jwtkm"
)

func JWKS(km *jwtkm.KeyManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		setJSON(w)
		jwks := km.PublicJWKS()
		json.NewEncoder(w).Encode(jwks)
	}
}
