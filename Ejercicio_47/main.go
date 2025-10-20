package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"Ejercicio_47/server"
	"Ejercicio_47/util"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

// Estructuras para peticiones JSON
type CertHashRequest struct {
	CertHash string `json:"certHash"`
}

type VerifyRequest struct {
	JWT             string `json:"jwt"`
	CurrentCertHash string `json:"currentCertHash"`
}

// Global para simular la clave del Issuer
var mu sync.Mutex

func main() {
	r := chi.NewRouter()

	// Configuración de CORS
	r.Use(cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST"},
		AllowedHeaders:   []string{"Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}).Handler)

	// Inicialización de claves del servidor (Issuer)
	if err := server.InitIssuerKeys(); err != nil {
		log.Fatalf("Error al inicializar claves del servidor: %v", err)
	}

	// --- Endpoints de la API ---
	r.Route("/api", func(r chi.Router) {
		r.Get("/client/hash", handleClientGetCertHash)
		r.Post("/token/issue", handleTokenIssue)
		r.Post("/verify", handleVerifyMtls)
	})

	// --- Servir archivos estáticos del frontend ---
	// NOTA: Debe servir la carpeta 'web'
	r.Handle("/*", http.FileServer(http.Dir("./web")))

	log.Println("Servidor iniciado en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

// 1. Cliente obtiene el hash de su certificado
func handleClientGetCertHash(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	// Simula la obtención del hash de certificado del cliente
	certHash, err := util.GenerateCertificateHash()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"certHash": certHash})
}

// 2. Servidor Emite el Token con el hash vinculado
func handleTokenIssue(w http.ResponseWriter, r *http.Request) {
	var req CertHashRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	jwtToken, err := server.IssueToken(req.CertHash)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"jwt": string(jwtToken)})
}

// 3. Servidor de Recursos Verifica el JWT y la Vinculación mTLS
func handleVerifyMtls(w http.ResponseWriter, r *http.Request) {
	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Llama a la lógica de verificación del Ejercicio 47
	err := server.VerifyTokenAndMtls(
		[]byte(req.JWT),
		req.CurrentCertHash,
	)

	if err != nil {
		log.Printf("Verificación mTLS fallida: %v", err)
		// Enviar 401 Unauthorized
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "Acceso concedido. Token mTLS válido."})
}

// Función auxiliar para simular la obtención del hash de un certificado inválido
func handleGetInvalidCertHash(w http.ResponseWriter, r *http.Request) {
	// Solo devolvemos un hash que no coincidirá
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"certHash": "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"})
}
