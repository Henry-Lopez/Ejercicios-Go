# Ejercicio_47 — Token vinculado a mTLS (x5t#S256)

**Resumen:**
Simulación de emisión y verificación de JWT vinculados a un certificado cliente (claim `cnf.x5t#S256`). Incluye un pequeño servidor HTTP que:
- genera un certificado cliente simulado y su hash (x5t#S256),
- emite un JWT firmado por el *Issuer* que contiene `cnf.x5t#S256`,
- verifica el JWT y compara el hash del token con el hash de la conexión (mTLS binding).

> Entorno: Go 1.18+ (se usa `github.com/lestrrat-go/jwx` y `github.com/go-chi/chi`).

## Estructura principal (según tu código)

ejecutalo  con go run main,go

Ejercicio_47/
├── cmd/ (o raíz)
│ └── main.go <- router HTTP, endpoints y servidor
├── server/
│ ├── issuer keys & IssueToken.go <- InitIssuerKeys, IssueToken, VerifyTokenAndMtls
├── util/
│ └── tls_sim.go <- GenerateCertificateHash (simula certificado y hash x5t#S256)
└── web/
├── index.html <- UI (generar hash, emitir JWT, verificar manual)
├── app.js <- lógica front que llama a la API
└── style.css

## Endpoints expuestos

- `GET  /api/client/hash`
  Simula la creación de un certificado cliente y devuelve:
  ```json
  { "certHash": "<x5t#S256 base64url>" }
POST /api/token/issue
Body:

json
Copiar código
{ "certHash": "<hash obtenido>" }
Responde:

json
Copiar código
{ "jwt": "<JWT firmado por Issuer>" }
POST /api/verify
Body:

json
Copiar código
{ "jwt": "<token>", "currentCertHash": "<hash de conexión>" }
Si OK → 200 con { "status": "Acceso concedido. Token mTLS válido." }

Si fallo → 401 con { "error": "<detalle>" }

Cómo ejecutar (rápido)
Instala dependencias y tidy (si hace falta):

bash
Copiar código
go mod tidy
Ejecuta el servidor:

bash
Copiar código
go run main.go
# o si tu entry está en cmd/server:
# go run ./cmd/server
Abre el front en:

arduino
Copiar código
http://localhost:8080
Ejemplos con curl
Generar hash de certificado (simulado):


curl -s http://localhost:8080/api/client/hash | jq
# -> {"certHash":"..."}
Emitir token vinculado:

curl -s -X POST http://localhost:8080/api/token/issue \
  -H "Content-Type: application/json" \
  -d '{"certHash":"<copiar_hash_aqui>"}' | jq
# -> {"jwt":"..."}
Verificar token vs hash (mTLS bind):

curl -s -X POST http://localhost:8080/api/verify \
  -H "Content-Type: application/json" \
  -d '{"jwt":"<token_aqui>","currentCertHash":"<hash_aqui>"}' | jq
# -> 200 OK o 401 Unauthorized con detalle

Notas técnicas y seguridad
util.GenerateCertificateHash() genera un certificado auto-firmado solo para simulación local y devuelve su SHA-256 en formato base64url sin padding (esto replica x5t#S256).
server.IssueToken firma con RS256 usando claves generadas en memoria (InitIssuerKeys). En un entorno real usarías claves persistentes y protecciones adicionales.
server.VerifyTokenAndMtls:
Verifica firma y expiración del JWT.
Extrae cnf.x5t#S256.
Compara con currentCertHash (hash de la conexión TLS real).
No usar este código tal cual en producción: es una simulación útil para pruebas y demos. Para producción:
Usar certificados reales y handshakes TLS para obtener el certificado del cliente.
Proteger y rotar claves privadas.
Registrar y auditar eventos (logs estructurados).
Validar correctamente tiempos (iat/exp) con time.Time y zona horaria.
Posibles mejoras / siguientes pasos
Exponer un endpoint que devuelva el token decodificado (claims) para debugging.
Guardar logs de emisión y verificación (request_id, timestamp, jti, resultado) para auditoría.
Sustituir la simulación por un handshake TLS real donde currentCertHash se extraiga del tls.ConnectionState().PeerCertificates.
Añadir manejo de errores más detallado y métricas (Prometheus).

Estado de entrega
Código incluido en repo: util (simulación), server (issuer + verifier), main (HTTP), web (UI).
Listo para ejecutar localmente y demostrar emisión/validación de tokens vinculados a certificados.