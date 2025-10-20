package models

import "time"

type AuditEntry struct {
	RequestID string    `json:"request_id"`
	Timestamp time.Time `json:"timestamp"`
	JTI       string    `json:"jti"`
	Sub       string    `json:"sub"`
	ISS       string    `json:"iss"`
	AUD       string    `json:"aud"`
	Resultado string    `json:"resultado"`
	Causa     string    `json:"causa"`
}
