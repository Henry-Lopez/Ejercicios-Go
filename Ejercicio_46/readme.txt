# Ejercicio 46 — Proof-of-Possession (PoP)

**Objetivo:**
Demostrar que el cliente posee la clave privada asociada a la clave pública incluida en un JWT mediante la firma de un reto (challenge).

---

## 🧩 Estructura del proyecto
Ejercicio_46/
├── client/
│ ├── keys.go ← genera par RSA y calcula JKT
│ └── sign.go ← firma el reto (Proof-of-Possession)
├── server/
│ ├── issue.go ← emite JWT con claim cnf.jkt
│ └── verify.go ← verifica JWT + firma (PoP)
├── util/
│ └── challenge.go ← genera reto aleatorio base64
├── web/
│ ├── index.html ← interfaz paso-a-paso
│ ├── app.js ← llamadas API y simulaciones
│ └── style.css
└── main.go ← servidor HTTP + rutas API

yaml
Copiar código

---

## ⚙️ Ejecución

1. **Instalar dependencias**
   ```bash
   go mod tidy
Ejecutar el servidor

bash
Copiar código
go run main.go
El servidor escuchará en http://localhost:8080.

Abrir el front

arduino
Copiar código
http://localhost:8080
🔁 Flujo del ejercicio
1️⃣ Cliente genera claves RSA y calcula su JKT (JSON Key Thumbprint).
2️⃣ Servidor emite un JWT con el claim cnf.jkt.
3️⃣ Cliente firma un reto aleatorio (challenge) con su clave privada.
4️⃣ Servidor verifica:

Firma del JWT (Issuer)

Coincidencia del cnf.jkt

Firma del reto → 200 OK o 401 Unauthorized

🧪 Endpoints principales
Método	Ruta	Descripción
POST	/api/client/init	Genera claves cliente y devuelve jkt.
POST	/api/token/issue	Emite JWT con cnf.jkt.
GET	/api/challenge	Devuelve reto aleatorio (challenge).
POST	/api/client/sign	Firma el reto con clave privada.
POST	/api/verify	Verifica JWT + PoP.

✅ Resultado esperado
El servidor emite y valida JWT con cnf.jkt.

La prueba de posesión (firma RSA SHA-256) se verifica correctamente.

Casos negativos (firma corrupta, reto erróneo, JWT manipulado) retornan 401.