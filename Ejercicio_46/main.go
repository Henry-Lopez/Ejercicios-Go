package main

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"path/filepath"
	"sync"

	"Ejercicio_46/client"
	"Ejercicio_46/server"
	"Ejercicio_46/util"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/lestrrat-go/jwx/v2/jwk"
)

// Global KeySet y Challenge para el servidor (simula el KeySet público)
var (
	GlobalClientKeySet jwk.Set
	GlobalChallenge    []byte
	mu                 sync.Mutex // Mutex para proteger GlobalClientKeySet
)

// Estructuras para peticiones JSON
type JKTRequest struct {
	JKT string `json:"jkt"`
}

type ChallengeRequest struct {
	Challenge string `json:"challenge"`
}

type VerifyRequest struct {
	JWT       string `json:"jwt"`
	Challenge string `json:"challenge"`
	Signature string `json:"signature"`
}

func main() {
	r := chi.NewRouter()

	// Configuración de CORS para permitir al frontend (localhost:8080) acceder a la API
	r.Use(cors.New(cors.Options{
		AllowedOrigins:   []string{"*"}, // Permite cualquier origen (usar localhost:8080 en producción)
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
		r.Post("/client/init", handleClientInitKeys)
		r.Post("/client/sign", handleClientSignChallenge)
		r.Post("/token/issue", handleTokenIssue)
		r.Get("/challenge", handleGetChallenge)
		r.Post("/verify", handleVerifyPoP)
	})

	// --- Servir archivos estáticos del frontend ---
	r.Handle("/*", http.FileServer(http.Dir("./web")))

	log.Println("Servidor iniciado en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

// Handler para servir el index.html por defecto
func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("web", "index.html"))
}

// 1. Genera claves del cliente y JKT
func handleClientInitKeys(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	if err := client.InitClientKeys(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Crear el KeySet público para que el servidor pueda buscar la clave más tarde
	clientJWK, _ := jwk.FromRaw(client.ClientPublicKey)
	clientJWK.Set(jwk.KeyIDKey, "client-pop-key")

	GlobalClientKeySet = jwk.NewSet()
	GlobalClientKeySet.AddKey(clientJWK)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"jkt": client.ClientJKT})
}

// 2. Emite el Token JWT con el JKT en el claim 'cnf'
func handleTokenIssue(w http.ResponseWriter, r *http.Request) {
	var req JKTRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	jwtToken, err := server.IssueToken(req.JKT)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"jwt": string(jwtToken)})
}

// 3. Genera y devuelve un reto (challenge)
func handleGetChallenge(w http.ResponseWriter, r *http.Request) {
	challenge, err := util.GenerateChallenge()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	GlobalChallenge = challenge // Guardamos el reto para la verificación

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"challenge": string(challenge)})
}

// 4. El cliente firma el reto (simulado en el backend)
func handleClientSignChallenge(w http.ResponseWriter, r *http.Request) {
	var req ChallengeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// SignChallenge ahora retorna string (Base64)
	signatureBase64, err := client.SignChallenge([]byte(req.Challenge))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"signature": signatureBase64})
}

// 5. Verifica el JWT y la Prueba de Posesión (PoP)
func handleVerifyPoP(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	var req VerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Decodificar la firma de Base64 a bytes
	signatureBytes, err := base64.StdEncoding.DecodeString(req.Signature)
	if err != nil {
		httpError(w, "Firma en formato Base64 inválido", http.StatusBadRequest)
		return
	}

	// Verificar JWT + PoP
	err = server.VerifyTokenAndPop(
		[]byte(req.JWT),
		[]byte(req.Challenge),
		signatureBytes,
		GlobalClientKeySet,
	)

	if err != nil {
		log.Printf("Verificación PoP fallida: %v", err)
		httpError(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "Acceso concedido. PoP válida."})
}

// Función auxiliar para escribir JSON de error
func httpError(w http.ResponseWriter, message string, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}
