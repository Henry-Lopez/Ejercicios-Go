package util

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"fmt"
	"math/big"
	"time"
)

// GenerateCertificateHash simula la obtención del certificado del cliente TLS y calcula su hash (x5t#S256).
func GenerateCertificateHash() (string, error) {
	// 1. Generar una clave privada (necesaria para firmar el certificado)
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", fmt.Errorf("error al generar clave privada: %w", err)
	}

	// 2. Crear un certificado auto-firmado simple.
	template := x509.Certificate{
		SerialNumber: big.NewInt(time.Now().Unix()),
		Subject: pkix.Name{
			Organization: []string{"Cliente mTLS"},
			CommonName:   "client.example.com",
		},
		NotBefore: time.Now(),
		NotAfter:  time.Now().AddDate(0, 0, 1),
		KeyUsage:  x509.KeyUsageDigitalSignature,
	}

	certBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return "", fmt.Errorf("error al crear certificado: %w", err)
	}

	// 3. Calcular el hash x5t#S256 (SHA-256 del DER del certificado)
	hashBytes := sha256.Sum256(certBytes)

	// El formato es base64url sin relleno.
	certHash := base64.RawURLEncoding.EncodeToString(hashBytes[:])

	fmt.Printf("[SIMULACIÓN] ✅ Certificado Cliente generado. Hash (x5t#S256): %s\n", certHash)

	return certHash, nil
}
