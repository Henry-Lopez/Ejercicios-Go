package server

import (
	"fmt"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

// VerifyTokenAndMtls realiza la verificación del JWT y la vinculación mTLS (x5t#S256).
// currentCertHash simula el hash del certificado obtenido en el handshake TLS actual.
func VerifyTokenAndMtls(
	tokenBytes []byte,
	currentCertHash string,
) error {

	// 1. Verificar la firma del JWT.
	token, err := jwt.Parse(tokenBytes, jwt.WithKey(jwa.RS256, IssuerPublicKey))
	if err != nil {
		return fmt.Errorf("error 401: JWT inválido o firma incorrecta del Issuer: %w", err)
	}

	fmt.Println("[SERVIDOR] ✅ JWT verificado. Firma y expiración válidas.")

	// 2. Extraer el valor 'cnf.x5t#S256'.
	cnf, ok := token.Get("cnf")
	if !ok || cnf == nil {
		return fmt.Errorf("error 401: JWT no contiene el claim de confirmación (cnf)")
	}
	cnfMap, ok := cnf.(map[string]interface{})
	if !ok {
		return fmt.Errorf("error 401: Formato del claim cnf inválido")
	}
	tokenCertHash, ok := cnfMap["x5t#S256"].(string)
	if !ok || tokenCertHash == "" {
		return fmt.Errorf("error 401: JWT no contiene el sub-claim 'cnf.x5t#S256'")
	}

	fmt.Printf("[SERVIDOR] Hash de Certificado extraído del token: %s\n", tokenCertHash)

	// --- PARTE 2: VERIFICAR LA VINCULACIÓN mTLS ---

	// 3. Comparar el hash del token con el hash de la conexión actual.
	if tokenCertHash != currentCertHash {
		return fmt.Errorf(
			"error 401: El hash del certificado de la conexión (%s) no coincide con el hash del token (%s). Acceso denegado.",
			currentCertHash,
			tokenCertHash,
		)
	}

	fmt.Println("[SERVIDOR] ✅ VINCULACIÓN mTLS EXITOSA: El hash del certificado coincide con el token.")

	return nil
}
