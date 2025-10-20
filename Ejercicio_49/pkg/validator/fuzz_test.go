package validator

import "testing"

// FuzzValidateToken: incluye seeds "normales" + seeds que disparan los triggers de crash
func FuzzValidateToken(f *testing.F) {
	// Seeds útiles: combinamos tokens válidos, corruptos y los triggers que forzan panic
	seeds := [][]byte{
		[]byte(`{"jti":"9b2f7c1e-8b6a-4a9a","sub":"user_123","iss":"auth.miapp.com","aud":"web-client","resultado":"éxito","causa":"ok"}`),
		[]byte(`{"jti":"abc123","sub":"alice","iss":"auth","aud":"app","resultado":"fallo","causa":"firma inválida"}`),
		[]byte(`not a json`),
		[]byte(`{"jti":12345}`),
		[]byte(``),
		[]byte(`{`),
		// --- TRIGGERS explícitos para provocar crash en la Variante OPCIÓN A ---
		// Estos son los payloads que tu validador reconoce y que provocan panic intencional:
		[]byte(`{"trigger_uncontrolled": true}`), // nil pointer deref
		[]byte(`{"trigger_index": true}`),        // index out of range
	}

	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		// Nota: la idea es llamar al validador y NO provocar panic en el test framework.
		// Si ValidateToken hace panic, el fuzzer lo detectará y lo reportará como fallo reproducible.
		_, _ = ValidateToken(data)
	})
}
