# Ejercicio 48 — Auditoría estructurada (Logs JSON)

**Objetivo:**
Registrar cada validación de token en formato JSON, incluyendo información útil para auditoría y trazabilidad de incidentes.

---

## 🧩 Estructura del proyecto

Ejercicio_48/
├── cmd/server/main.go → servidor HTTP (Gin)
├── pkg/validator/
│ ├── validator.go → función ValidateToken (valida y genera logs)
│ └── validator_test.go → pruebas básicas
└── logs/
└── audit.log → archivo de auditoría JSON (salida)

yaml
Copiar código

---

## 🧠 Qué hace

Cada validación genera una línea JSON estructurada con:
```json
{
  "time": "2025-10-20T19:32:45Z",
  "request_id": "req-12345",
  "jti": "abc123",
  "sub": "alice",
  "iss": "auth.miapp.com",
  "aud": "web-client",
  "resultado": "éxito",
  "causa": "ok"
}
Esto permite analizar métricas, detectar incidentes o correlacionar eventos en logs.

⚙️ Ejecución
1. Instalar dependencias
bash
Copiar código
go mod tidy
2. Ejecutar servidor
bash
Copiar código
go run cmd/server/main.go
El endpoint principal:

bash
Copiar código
POST http://localhost:8080/api/validate
Recibe un JSON con campos del token y responde con el resultado.

🧾 Ejemplo de uso
Petición válida
bash
Copiar código
curl -s -X POST http://localhost:8080/api/validate \
  -H "Content-Type: application/json" \
  -d '{"jti":"123","sub":"user1","iss":"auth","aud":"web","resultado":"éxito","causa":"ok"}'
Respuesta:

json
Copiar código
{"ok": true, "msg": "token válido"}
Petición inválida
bash
Copiar código
curl -s -X POST http://localhost:8080/api/validate \
  -H "Content-Type: application/json" \
  -d 'not json'
Respuesta:

json
Copiar código
{"ok": false, "error": "invalid JSON"}
Y se genera un log en logs/audit.log.

🧩 Resultado esperado
Cada petición se registra como línea JSON.
Si ocurre un error o validación fallida, también queda logueada.
Los logs pueden procesarse con herramientas como jq, grep, o dashboards de monitoreo.