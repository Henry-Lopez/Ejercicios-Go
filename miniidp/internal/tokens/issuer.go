package tokens

import (
	"crypto/rsa"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"miniidp/internal/jwtkm"
)

// NewAccessToken firma un JWT de acceso RS256 con kid del KeyManager.
func NewAccessToken(km *jwtkm.KeyManager, sub string, ttl time.Duration) (string, error) {
	return signWithKM(km, CustomClaims{
		Type:             "access",
		RegisteredClaims: NewRegistered(sub, ttl),
	})
}

// NewRefreshToken firma un JWT de refresh RS256 con kid del KeyManager.
func NewRefreshToken(km *jwtkm.KeyManager, sub string, ttl time.Duration) (string, error) {
	return signWithKM(km, CustomClaims{
		Type:             "refresh",
		RegisteredClaims: NewRegistered(sub, ttl),
	})
}

// ✅ CORREGIDO: extrae *rsa.PrivateKey en vez de **rsa.PrivateKey
func signWithKM(km *jwtkm.KeyManager, claims CustomClaims) (string, error) {
	jwkKey := km.ActivePrivateKey()
	kid := jwkKey.KeyID()

	// Extraemos el tipo correcto desde el JWK
	var priv rsa.PrivateKey
	if err := jwkKey.Raw(&priv); err != nil {
		return "", err
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = kid
	return tok.SignedString(&priv)
}

// ParseAndValidate valida un JWT (access o refresh) contra cualquier key pública del KM.
// Devuelve CustomClaims si es válido.
func ParseAndValidate(km *jwtkm.KeyManager, tokenString string) (*CustomClaims, error) {
	keyfunc := func(t *jwt.Token) (any, error) {
		if kid, _ := t.Header["kid"].(string); kid != "" {
			if pub := km.PublicKeyByKID(kid); pub != nil {
				var rsaPub rsa.PublicKey
				if err := pub.Raw(&rsaPub); err != nil {
					return nil, err
				}
				return &rsaPub, nil
			}
		}
		all := km.AllPublicKeys()
		if len(all) == 0 {
			return nil, errors.New("no public keys available")
		}
		var rsaPub rsa.PublicKey
		if err := all[0].Raw(&rsaPub); err != nil {
			return nil, err
		}
		return &rsaPub, nil
	}

	var claims CustomClaims
	_, err := jwt.ParseWithClaims(tokenString, &claims, keyfunc,
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}))
	if err != nil {
		return nil, err
	}
	return &claims, nil
}
