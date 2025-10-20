package client

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

//Función que implementa la PRUEBA DE POSESIÓN

// SignChallenge firma criptográficamente un "reto" (challenge) usando la clave privada del cliente.
// Retorna la firma codificada en Base64 para transmisión segura.
func SignChallenge(challenge []byte) (string, error) {
	if ClientPrivateKey == nil {
		return "", fmt.Errorf("la clave privada del cliente no ha sido inicializada")
	}
	//SHA-256 siempre produce exactamente 32 bytes, sin importar el tamaño de entrada
	// Hasheamos el reto con SHA256 antes de firmar.
	hashed := sha256.Sum256(challenge)

	// rsa.SignPKCS1v15 requiere la clave privada, el algoritmo de hash y el hash del mensaje.
	//Es una función que realiza una firma digital RSA usando el estándar PKCS#1 v1.5.
	signature, err := rsa.SignPKCS1v15(
		rand.Reader,      // Aleatoriedad criptográfica
		ClientPrivateKey, // 🔑 CLAVE PRIVADA (PRUEBA DE POSESIÓN)
		crypto.SHA256,    // Algoritmo de hash usado
		hashed[:],        // Hash a firmar
	)

	if err != nil {
		return "", fmt.Errorf("error al firmar el reto: %w", err)
	}
	// base64.StdEncoding a - z.EncodeToString() convierte bytes binarios a texto
	// Codificar la firma en Base64 para transmisión segura
	signatureBase64 := base64.StdEncoding.EncodeToString(signature)

	fmt.Printf("[CLIENTE] ✅ Reto firmado con éxito (longitud de la firma: %d bytes).\n", len(signature))
	return signatureBase64, nil
}
