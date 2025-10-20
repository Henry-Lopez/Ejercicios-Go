🧩 Mini-IdP — Ejercicio 50

Servicio emisor JWT con rotación de claves, CORS, CSRF, rate limit y pruebas integradas.

📘 Descripción general

Este proyecto implementa un servidor de identidad (IdP) minimalista en Go, acompañado de un frontend React/Vite para demostrar el flujo completo de autenticación.

Cumple los requisitos del Ejercicio 50 — Mini-IdP completo:

Endpoints /login, /refresh, /jwks, /healthz

JWT RS256 con kid y rotación automática de claves

Rate-limit, CORS, CSRF, logging estructurado

Estructura por capas (cmd/, internal/)

Tests unitarios e integración

🏗️ Estructura del proyecto
miniidp/
│
├── cmd/
│   └── idp/
│       └── main.go             # Entry point del servidor
│
├── internal/
│   ├── config/                 # Carga de configuración y variables de entorno
│   ├── handlers/               # Endpoints (login, refresh, me, jwks, health)
│   ├── httpserver/             # Router, middlewares globales, CORS y CSRF
│   ├── jwtkm/                  # KeyManager con rotación RSA y JWKS
│   ├── middleware/             # Middleware de autenticación
│   ├── mw/                     # Logger, recover
│   ├── store/                  # Mock de usuarios y sesiones
│   └── tokens/                 # Generación y validación de JWT RS256
│
├── test/                       # Pruebas unitarias e integración
│
└── web/                        # Frontend React/Vite (interfaz de login y dashboard)

⚙️ Configuración del entorno

Crea un archivo .env en la raíz del proyecto:

# Configuración general
ADDR=:8080
LOG_LEVEL=INFO

# Control de CORS y CSRF
ALLOWED_ORIGINS=http://localhost:5173
DISABLE_CSRF=1           # (desactiva CSRF en desarrollo local)

# JWT y rotación
ACCESS_TTL=2m
REFRESH_TTL=15m
KEY_ROTATION_INTERVAL=1m

# Rate limit
RATE_MAX=60
RATE_WINDOW=1m

▶️ Cómo ejecutar el servidor
1️⃣ Instala dependencias Go
go mod tidy

2️⃣ Ejecuta el backend
go run ./cmd/idp


El servidor escuchará en http://localhost:8080.

Verás logs como:

INFO server listening addr=:8080
INFO CSRF protection DISABLED (dev/test mode)

💻 Cómo ejecutar el frontend

En otra terminal:

cd web
npm install
npm run dev


Abre en el navegador:

http://localhost:5173


Inicia sesión con alguno de los usuarios mock:

Email	Contraseña	Rol
demo@miniidp.local
demo123	admin
henry@example.com
henry123	user

Si el flujo es correcto verás:

Bienvenido al Panel
Sesión iniciada como: Demo User
demo@miniidp.local

🔐 Endpoints principales
Método	Endpoint	Descripción
POST	/login	Verifica usuario/clave y devuelve access_token + cookie refresh_token.
POST	/refresh	Usa cookie refresh_token para emitir un nuevo access_token.
GET	/jwks	Devuelve la lista de claves públicas RSA (kid, n, e).
GET	/me	Devuelve los datos del usuario autenticado.
GET	/healthz	Verifica disponibilidad del servicio.

🧪 Cómo ejecutar los tests
1️⃣ Ejecutar pruebas unitarias y de integración
go test ./... -v

2️⃣ Ejemplo de salida esperada
=== RUN   TestHealth
--- PASS: TestHealth (0.00s)
=== RUN   TestJWKS
--- PASS: TestJWKS (0.01s)
=== RUN   TestFullLoginFlow
--- PASS: TestFullLoginFlow (0.15s)
PASS
ok  	miniidp/test	0.23s


Esto valida que:

El servidor arranca correctamente.

/jwks publica las claves.

Flujo login → refresh → me funciona end-to-end.

🧩 Tecnologías clave
Capa	Librerías / tecnologías
Backend	Go 1.22+, chi, gorilla/csrf, slog, httprate, golang-jwt/jwt/v5
Seguridad	JWT RS256 + kid, rotación RSA, refresh cookies
Frontend	React 18 + Vite + TypeScript + Tailwind
Testing	go test, mocks simples (store)
🧠 Conceptos integrados (por qué cumple el enunciado)

✔️ JWT RS256 con rotación → firmado por jwtkm.KeyManager, expuesto en /jwks
✔️ Rate limit → httprate.Limit(cfg.RateMax, cfg.RateWindow)
✔️ CORS / CSRF → configurables por entorno
✔️ Logs estructurados → slog en todos los handlers
✔️ Estructura por capas (cmd/internal) → separa responsabilidades
✔️ Flujo funcional y testeado end-to-end

📦 Resultado final esperado

Backend corriendo en :8080

Frontend React en :5173

Flujo completo funcional:

/login → JWT → /me → /refresh


Tests PASS en todos los módulos