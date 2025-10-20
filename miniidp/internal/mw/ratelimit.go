package mw

import (
	"net/http"
	"time"

	"github.com/go-chi/httprate"
)

// LimitByIP es un helper opcional para configurar httprate de forma declarativa.
func LimitByIP(max int, window time.Duration) func(next http.Handler) http.Handler {
	return httprate.Limit(max, window)
}
