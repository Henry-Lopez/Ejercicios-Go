package util

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

// GenerateChallenge crea una string aleatoria de 32 bytes codificada en Base64URL.
func GenerateChallenge() ([]byte, error) {
	const challengeLength = 32
	randomBytes := make([]byte, challengeLength)

	_, err := rand.Read(randomBytes)
	if err != nil {
		return nil, fmt.Errorf("error al generar bytes aleatorios para el reto: %w", err)
	}

	challengeBase64 := base64.RawURLEncoding.EncodeToString(randomBytes) //Convierte un número secreto aleatorio en texto seguro para usar en URLs

	fmt.Printf("[UTIL] ✅ Reto aleatorio generado con éxito (Base64URL): %s...\n", challengeBase64[:10])

	return []byte(challengeBase64), nil
}
