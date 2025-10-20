package server

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"fmt"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

// VerifyTokenAndPop realiza la doble verificación (JWT + Proof-of-Possession).
func VerifyTokenAndPop(
	tokenBytes []byte,
	challenge []byte,
	clientSignature []byte,
	clientKeySet jwk.Set,
) error {
	ctx := context.Background()

	// 1. Verificar la firma del JWT.
	token, err := jwt.Parse(tokenBytes, jwt.WithKey(jwa.RS256, IssuerPublicKey))
	if err != nil {
		return fmt.Errorf("error 401: JWT inválido o firma incorrecta del Issuer: %w", err)
	}

	fmt.Println("[SERVIDOR] ✅ JWT verificado. Firma y expiración válidas.")

	// 2. Extracción de 'cnf.jkt'.
	cnf, ok := token.Get("cnf")
	if !ok || cnf == nil {
		return fmt.Errorf("error 401: JWT no contiene el claim de confirmación (cnf)")
	}
	cnfMap, ok := cnf.(map[string]interface{})
	if !ok {
		return fmt.Errorf("error 401: Formato del claim cnf inválido")
	}
	jktValue, ok := cnfMap["jkt"].(string)
	if !ok || jktValue == "" {
		return fmt.Errorf("error 401: JWT no contiene el sub-claim 'cnf.jkt'")
	}

	fmt.Printf("[SERVIDOR] JKT extraído del token: %s\n", jktValue)

	// --- PARTE 2: VERIFICAR LA PRUEBA DE POSESIÓN (PoP) ---

	// 3. Buscar la clave pública del cliente usando el JKT (Thumbprint).
	var key jwk.Key
	iter := clientKeySet.Keys(ctx)

	for iter.Next(ctx) {
		// Obtener la clave actual del iterador
		k := iter.Pair().Value.(jwk.Key)

		// Calcular el JKT de la clave actual y compararlo con el JKT del token.
		currentThumbprint, err := k.Thumbprint(crypto.SHA256)
		if err != nil {
			continue
		}
		currentJKT := base64.RawURLEncoding.EncodeToString(currentThumbprint)

		if currentJKT == jktValue {
			key = k
			break
		}
	}

	if key == nil {
		return fmt.Errorf("error 401: No se pudo encontrar la clave pública para el JKT '%s' (Proof-of-Possession fallido)", jktValue)
	}

	// 4. Convertir la clave y hashear el reto.
	var rawKey interface{}
	if err := key.Raw(&rawKey); err != nil {
		return fmt.Errorf("error interno: Falló la conversión de JWK a clave pública RSA")
	}
	clientPubKey, ok := rawKey.(*rsa.PublicKey)
	if !ok {
		return fmt.Errorf("error interno: La clave encontrada no es RSA")
	}

	hashedChallenge := sha256.Sum256(challenge)

	// 5. Verificar la firma del Reto (Proof-of-Possession).
	err = rsa.VerifyPKCS1v15(
		clientPubKey,
		crypto.SHA256,
		hashedChallenge[:],
		clientSignature,
	)

	if err != nil {
		return fmt.Errorf("error 401: La firma del reto es inválida para el JKT provisto (Proof-of-Possession fallido): %w", err)
	}

	fmt.Println("[SERVIDOR] ✅ PRUEBA DE POSESIÓN EXITOSA: La clave asociada al JKT firmó correctamente el reto.")

	return nil
}
