package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"Ejercicio_48/internal/audit"
	"Ejercicio_48/pkg/models"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	// Grupo API
	api := router.Group("/api")
	{
		api.POST("/audit", logAuditHandler)
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok", "timestamp": time.Now()})
		})
		api.GET("/logs", getLogsHandler) // 👈 NUEVO ENDPOINT
	}

	// Servir el frontend
	router.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/" {
			c.File("./web/index.html")
			return
		}

		fullPath := filepath.Join("./web", path)
		if _, err := os.Stat(fullPath); err == nil {
			c.File(fullPath)
			return
		}

		c.Status(http.StatusNotFound)
	})
}

// =======================
//   Handlers API
// =======================

func logAuditHandler(c *gin.Context) {
	var entry models.AuditEntry
	if err := c.ShouldBindJSON(&entry); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if reqID, ok := c.Get("request_id"); ok {
		entry.RequestID = reqID.(string)
	}

	audit.LogAudit(entry)
	c.JSON(http.StatusOK, gin.H{"status": "registrado", "data": entry})
}

func getLogsHandler(c *gin.Context) {
	data, err := os.ReadFile("logs/audit.log")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo leer el archivo de logs"})
		return
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	var entries []map[string]any

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err == nil {
			entries = append(entries, obj)
		}
	}

	c.JSON(http.StatusOK, entries)
}
