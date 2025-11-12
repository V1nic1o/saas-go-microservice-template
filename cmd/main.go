package main

import (
	"log"
	"os"
	"saas_app_template/internal/modules/auth"
	"saas_app_template/internal/transport"

	"github.com/joho/godotenv" // Para cargar .env
)

func main() {
	// Cargar variables de entorno desde .env (solo en desarrollo)
	if _, err := os.Stat(".env"); err == nil {
		err := godotenv.Load(".env")
		if err != nil {
			log.Fatalf("Error loading .env file: %v", err)
		}
	}

	// 1. Cargar la clave pública para validar tokens
	publicKeyPath := os.Getenv("PUBLIC_KEY_PATH")
	if err := auth.LoadPublicKey(publicKeyPath); err != nil {
		log.Fatalf("FALLO CRITICO: No se pudo cargar la clave pública para JWT: %v", err)
	}

	// 2. Configurar y obtener el router
	router := transport.SetupRouter()

	// 3. Iniciar el servidor
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("🔥 Servidor SaaS iniciado en el puerto :%s", port)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Error al iniciar el servidor: %v", err)
	}
}
