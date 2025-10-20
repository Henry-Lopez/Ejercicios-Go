package client

import (
	"crypto"          // Paquete base para algoritmos criptográficos
	"crypto/rand"     // Generador de números aleatorios criptográficamente seguros
	"crypto/rsa"      // Implementación del algoritmo RSA (Rivest-Shamir-Adleman)
	"encoding/base64" // Codificación Base64 para representar datos binarios como texto
	"fmt"             // Formateo de strings y manejo de errores

	"github.com/lestrrat-go/jwx/v2/jwk"
)

// Global (para simplificar el ejemplo):
var (
	ClientPrivateKey *rsa.PrivateKey // Para PROBAR posesión
	ClientPublicKey  *rsa.PublicKey  // Para identificar al cliente
	ClientJKT        string          // "Huella digital" de la clave pública
)

// InitClientKeys genera el par de claves RSA del cliente y calcula su JKT.
func InitClientKeys() error {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048) //bits , 256 bytes
	if err != nil {
		return fmt.Errorf("error al generar clave privada del cliente: %w", err)
	}

	ClientPrivateKey = privateKey
	ClientPublicKey = &privateKey.PublicKey //puntero a la clave publica

	clientJWK, err := jwk.FromRaw(ClientPublicKey) // jwk.FromRaw() convierte una clave nativa de Go a formato JWK
	// Ejemplo de JWK:
	// {
	//   "kty": "RSA",           ← Tipo de clave
	//   "n": "base64...",       ← Módulo (parte de la clave pública RSA)
	//   "e": "AQAB"             ← Exponente público (generalmente 65537)
	// }
	if err != nil {
		return fmt.Errorf("error al crear JWK desde clave pública: %w", err)
	}

	thumbprintBytes, err := clientJWK.Thumbprint(crypto.SHA256) // - crypto.SHA256: Usa el algoritmo de hash SHA-256
	// - Resultado: Un array de 32 bytes (256 bits)
	if err != nil {
		return fmt.Errorf("error al calcular JKT: %w", err)
	}
	// Base64.RawURLEncoding.EncodeToString() codifica bytes a texto
	encodedJKT := base64.RawURLEncoding.EncodeToString(thumbprintBytes)
	// Guardar el JKT en la variable global
	// Este valor se enviará al servidor y se incluirá en el JWT
	ClientJKT = encodedJKT

	fmt.Printf("[CLIENTE] ✅ Claves RSA y JKT generados. JKT (cnf): %s\n", ClientJKT)

	return nil
}
