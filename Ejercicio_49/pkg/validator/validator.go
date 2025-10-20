package validator

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Token representa la forma esperada del payload.
type Token struct {
	JTI       string    `json:"jti"`
	Sub       string    `json:"sub"`
	ISS       string    `json:"iss"`
	AUD       string    `json:"aud"`
	Resultado string    `json:"resultado"`
	Causa     string    `json:"causa"`
	ParsedAt  time.Time `json:"-"`
}

var (
	ErrEmpty        = errors.New("empty input")
	ErrInvalidField = errors.New("invalid field")
	ErrBadFormat    = errors.New("bad format / not JSON")
)

func normalizeResultado(r string) string {
	return strings.ToLower(strings.TrimSpace(r))
}

// ValidateToken parsea y valida el token.
// ADVERTENCIA: Esta versión incluye triggers de prueba que pueden provocar panics
// no controlados si el body contiene las claves:
//   - "trigger_uncontrolled": true  -> nil pointer deref
//   - "trigger_index": true         -> index out of range
//
// Estos triggers están pensados SOLO para pruebas locales (fuzzing / supervisores).
func ValidateToken(data []byte) (*Token, error) {
	if len(data) == 0 {
		return nil, ErrEmpty
	}

	// ---------- TRIGGERS DE PRUEBA (OPCIÓN A) ----------
	// Si el body contiene la secuencia exacta, provocamos un panic no controlado.
	// 1) nil pointer deref
	if bytes.Contains(data, []byte(`"trigger_uncontrolled":true`)) {
		// nil dereference -> panic runtime
		var p *int
		*p = 1
	}

	// 2) index out of range
	if bytes.Contains(data, []byte(`"trigger_index":true`)) {
		arr := []int{}
		_ = arr[1] // index out of range -> panic
	}
	// --------------------------------------------------

	var t Token
	decErr := json.Unmarshal(data, &t)
	if decErr != nil {
		// si no es JSON válido, devolvemos ErrBadFormat
		return nil, ErrBadFormat
	}

	// Normalizaciones básicas
	t.Resultado = normalizeResultado(t.Resultado)
	t.ParsedAt = time.Now()

	// Validaciones sencillas:
	if len(strings.TrimSpace(t.JTI)) == 0 ||
		len(strings.TrimSpace(t.Sub)) == 0 ||
		len(strings.TrimSpace(t.ISS)) == 0 ||
		len(strings.TrimSpace(t.AUD)) == 0 {
		return &t, ErrInvalidField
	}

	// Resultado aceptado: "éxito", "exito" o "fallo"
	if t.Resultado != "éxito" && t.Resultado != "exito" && t.Resultado != "fallo" {
		return &t, ErrInvalidField
	}

	// Causa no debe ser absurdamente grande
	if len(t.Causa) > 2000 {
		return &t, ErrInvalidField
	}

	return &t, nil
}
