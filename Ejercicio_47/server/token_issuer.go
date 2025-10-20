package server

import (
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

var (
	IssuerPrivateKey *rsa.PrivateKey
	IssuerPublicKey  *rsa.PublicKey
)

func InitIssuerKeys() error {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("error al generar clave privada del Issuer: %w", err)
	}

	IssuerPrivateKey = privateKey
	IssuerPublicKey = &privateKey.PublicKey

	fmt.Println("[SERVIDOR] ✅ Claves RSA del Issuer generadas.")
	return nil
}

// IssueToken crea y firma un JWT, vinculando el hash del certificado del cliente (x5t#S256).
func IssueToken(certHash string) ([]byte, error) {
	token := jwt.New()

	token.Set(jwt.IssuerKey, "auth-server.example.com")
	token.Set(jwt.AudienceKey, []string{"resource-server.example.com"})
	token.Set(jwt.ExpirationKey, time.Now().Add(time.Hour).Unix())

	// Establecer el claim 'cnf' con el hash del certificado (x5t#S256).
	confirmation := map[string]interface{}{
		"x5t#S256": certHash, // Claim estándar para vincular el token al certificado TLS
	}
	token.Set("cnf", confirmation)

	signedToken, err := jwt.Sign(token, jwt.WithKey(jwa.RS256, IssuerPrivateKey))
	if err != nil {
		return nil, fmt.Errorf("error al firmar el token JWT: %w", err)
	}

	fmt.Printf("[SERVIDOR] ✅ JWT con 'cnf.x5t#S256' emitido. Hash: %s\n", certHash)
	return signedToken, nil
}
