# Ejercicio 49 — Fuzzing del Parser con Frontend

**Objetivo:**
Probar la robustez del validador `ValidateToken` frente a entradas malformadas y simular *panics* controlados y no controlados.

---

## 🚀 Estructura

Ejercicio_49/
├── cmd/server/main.go → servidor HTTP (Gin)
├── pkg/validator/
│ ├── validator.go → lógica de validación (con triggers)
│ └── fuzz_test.go → pruebas fuzz
└── web/
├── index.html → interfaz para probar JSON y panics
├── script.js
└── style.css

yaml
Copiar código

---

## 🧩 Cómo ejecutarlo

### 1. Instalar dependencias
```bash
go mod tidy
2. Iniciar el servidor
bash
Copiar código
go run cmd/server/main.go
Abrí en tu navegador: http://localhost:8081

💻 Uso desde el frontend
Pega un JSON o deja el ejemplo.

Marca un trigger:

Trigger UNCONTROLLED → panic por nil pointer.

Trigger INDEX OOB → panic por índice fuera de rango.

Pulsa Validar / Enviar:

Si hay recover() activo → devuelve error capturado.

Si no hay recover() → el servidor se cae (panic real).

Ejemplo de JSON válido:

json
Copiar código
{"jti":"abc123","sub":"alice","iss":"auth","aud":"app","resultado":"éxito","causa":"ok"}
Ejemplo de crash:

json
Copiar código
{"trigger_uncontrolled": true}
🧪 Fuzz Testing
Ejecutar fuzz normal (2 minutos):

bash
Copiar código
go test ./pkg/validator -run=FuzzValidateToken -fuzz=FuzzValidateToken -fuzztime=2m
Si fuzz_test.go incluye seeds con triggers ("trigger_uncontrolled" o "trigger_index"), el fuzzer detectará y guardará el crash en:

swift
Copiar código
pkg/validator/testdata/fuzz/FuzzValidateToken/
🔒 Revertir cambios
Quita los bloques trigger_* en validator.go.

Reactiva recover() en main.go.

Borra seeds peligrosos en fuzz_test.go.

Reiniciá el servidor normalmente.

✅ Resultado esperado
Prueba	Resultado
Front sin triggers	Validación exitosa
Front con triggers	Panic controlado o crash
Fuzzer sin seeds	Sin fallos
Fuzzer con seeds	Detecta crash reproducible