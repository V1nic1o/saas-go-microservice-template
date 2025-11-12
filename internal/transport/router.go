package transport

import (
	"net/http"

	"saas_app_template/internal/modules/_template" // Importa el módulo de ejemplo
	"saas_app_template/internal/modules/auth"      // Importa nuestro middleware

	"github.com/gin-gonic/gin"
)

// SetupRouter configura todas las rutas de la aplicación.
func SetupRouter() *gin.Engine {
	// Usar gin.ReleaseMode en producción
	router := gin.Default()

	// --- RUTAS PÚBLICAS Y DE SALUD ---
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "La aplicación SaaS está viva y lista."})
	})

	// --- GRUPO AUTENTICADO ---
	// Todas las rutas dentro de este grupo requieren un token JWT válido
	protected := router.Group("/api/v1")
	protected.Use(auth.AuthMiddleware()) // Aplica el guardia de seguridad
	{
		// 1. Rutas del Módulo de Cotizaciones (Reemplazar _template)
		templateHandlers := _template.NewHandlers()

		protected.GET("/cotizaciones", templateHandlers.GetQuotes)

		// 2. Rutas del Módulo de Facturación (Requiere un permiso específico)
		// Ejemplo de ruta que requiere el permiso "app_facturacion"
		protected.POST("/facturas", func(c *gin.Context) {
			if !auth.HasPermission(c, "app_facturacion") {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Permiso 'app_facturacion' requerido."})
				return
			}
			c.JSON(http.StatusOK, gin.H{"message": "Factura creada exitosamente!"})
		})
	}

	return router
}
