package main

import (
	"Ejercicio_48/internal/api"
	"Ejercicio_48/internal/logger"
	"Ejercicio_48/internal/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	logger.InitLogger()

	router := gin.Default()
	router.Use(middleware.RequestID())

	api.RegisterRoutes(router)

	router.Run(":8080")
}
