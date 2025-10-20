package store

import "sync"

// Muy simple: refreshToken -> userID
var (
	sessionsMu sync.RWMutex
	sessions   = map[string]string{}
)

// SaveSession guarda el refresh token válido para el usuario.
func SaveSession(userID, refreshToken string) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	sessions[refreshToken] = userID
}

// ValidateSession verifica si el refresh token está activo y devuelve userID.
func ValidateSession(refreshToken string) (string, bool) {
	sessionsMu.RLock()
	defer sessionsMu.RUnlock()
	uid, ok := sessions[refreshToken]
	return uid, ok
}

// RevokeSession elimina un refresh token (por logout o rotación agresiva).
func RevokeSession(refreshToken string) {
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	delete(sessions, refreshToken)
}
