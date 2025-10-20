package main

import (
	"encoding/json"

	"log"
	"net/http"
	"os"

	"Ejercicio_49/pkg/validator"

	"github.com/gin-gonic/gin"
)

func main() {
	// logging básico
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	router := gin.Default()

	// NOTE: intencionalmente NO añadimos middleware recover() aquí,
	// porque necesitamos que los panics dentro de validator provoquen
	// un crash real del proceso para la prueba (OPCIÓN A).
	// Si querés volver a capturarlos, añadí de nuevo el middleware recover().

	// Endpoint: validar (usa validator.ValidateToken)
	router.POST("/api/validate", func(c *gin.Context) {
		body, err := c.GetRawData()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"ok": false, "error": "no se pudo leer body"})
			return
		}

		// Intentamos parsearlo a mapa para triggers desde el front
		var probe map[string]any
		_ = json.Unmarshal(body, &probe)

		// Triggers informativos - *estos no provocan el crash*; solo ayudan en logging
		if probe != nil {
			if v, ok := probe["info"]; ok {
				_ = v // no hacemos nada, solo posible uso
			}
		}

		// Llamamos al validador real (que ahora contiene triggers no controlados)
		tok, err := validator.ValidateToken(body)
		if err != nil {
			// Devolvemos error (en caso de ErrBadFormat o ErrInvalidField)
			if tok != nil {
				c.JSON(http.StatusOK, gin.H{"ok": false, "error": err.Error(), "token": tok})
				return
			}
			c.JSON(http.StatusOK, gin.H{"ok": false, "error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"ok": true, "token": tok})
	})

	// Servimos el front estático
	router.Static("/", "./web")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	addr := ":" + port
	log.Printf("Servidor iniciado en http://localhost%s (PID %d) - Ready", addr, os.Getpid())
	// El servidor quedará vivo hasta que ocurra un panic no controlado o lo detengas.
	router.Run(addr)
}
