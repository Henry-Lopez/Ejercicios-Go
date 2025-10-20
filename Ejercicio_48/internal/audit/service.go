package audit

import (
	"time"

	"Ejercicio_48/internal/logger"
	"Ejercicio_48/pkg/models"
)

func LogAudit(entry models.AuditEntry) {
	entry.Timestamp = time.Now()

	logger.Log.Info("Auditoría JWT",
		"request_id", entry.RequestID,
		"timestamp", entry.Timestamp.Format(time.RFC3339),
		"jti", entry.JTI,
		"sub", entry.Sub,
		"iss", entry.ISS,
		"aud", entry.AUD,
		"resultado", entry.Resultado,
		"causa", entry.Causa,
	)
}
