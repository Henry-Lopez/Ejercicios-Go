package server

import (
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa" // Necesario para jwa.RS256
	"github.com/lestrrat-go/jwx/v2/jwt"
)

// Variables globales para las claves del servidor (Issuer/Resource Server).
var (
	IssuerPrivateKey *rsa.PrivateKey // Clave privada del servidor para FIRMAR
	IssuerPublicKey  *rsa.PublicKey  // Clave pública del servidor para VERIFICAR
)

// InitIssuerKeys genera un par de claves RSA que el servidor usará para firmar los JWTs.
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

// IssueToken crea y firma un JWT, inyectando el JKT del cliente.
// Recibe el clientJkt (thumbprint de la clave pública del cliente)
func IssueToken(clientJkt string) ([]byte, error) {
	token := jwt.New()
	//Retorna el token firmado como []byte
	token.Set(jwt.IssuerKey, "auth-server.example.com")                 //Crea un nuevo JWT vacío
	token.Set(jwt.AudienceKey, []string{"resource-server.example.com"}) // Establece el emisor del token (quién lo creó)
	token.Set(jwt.ExpirationKey, time.Now().Add(time.Hour).Unix())      //Establece el audiencia (quién debe aceptar el token)
	token.Set(jwt.IssuedAtKey, time.Now().Unix())                       //Tiempo de expiración: 1 hora desde ahora

	// Establecer el claim 'cnf' con el JKT del cliente.
	confirmation := map[string]interface{}{ //Crea un contenedor para metadatos de confirmación
		"jkt": clientJkt, //jkt = JSON Key Thumbprint (estándar)
	}
	token.Set("cnf", confirmation) // Esto vincula el token a la clave pública del cliente PEGA EN RESUMEN
	//CNF ES COMO LA HUELLA DEL CONTENEDOR
	// Usamos jwa.RS256
	signedToken, err := jwt.Sign(token, jwt.WithKey(jwa.RS256, IssuerPrivateKey))
	//FIRMA el token usando:
	//Algoritmo: RS256 (RSA + SHA256)
	//Clave: IssuerPrivateKey (clave privada del servidor)
	if err != nil {
		return nil, fmt.Errorf("error al firmar el token JWT: %w", err)
	}

	fmt.Printf("[SERVIDOR] ✅ JWT con 'cnf.jkt' emitido y firmado. cnf: %s\n", clientJkt)
	return signedToken, nil
}
