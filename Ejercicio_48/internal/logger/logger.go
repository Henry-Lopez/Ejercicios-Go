package logger

import (
	"log"
	"log/slog"
	"os"
)

var Log *slog.Logger

func InitLogger() {
	if _, err := os.Stat("logs"); os.IsNotExist(err) {
		_ = os.Mkdir("logs", 0755)
	}

	file, err := os.OpenFile("logs/audit.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("no se pudo crear archivo de logs: %v", err)
	}

	handler := slog.NewJSONHandler(file, &slog.HandlerOptions{Level: slog.LevelInfo})
	Log = slog.New(handler)
}
