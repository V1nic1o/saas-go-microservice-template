package _template

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handlers contiene los métodos que manejarán las peticiones HTTP.
type Handlers struct {
	// Aquí inyectarías la lógica de servicio (service.go)
}

func NewHandlers() *Handlers {
	return &Handlers{}
}

// GetQuotes es un handler de ejemplo para el módulo de cotizaciones.
func (h *Handlers) GetQuotes(c *gin.Context) {
	// Lógica de negocio para obtener cotizaciones

	userID, _ := c.Get("user_id")   // ID del usuario autenticado
	perms, _ := c.Get("user_perms") // Permisos que el usuario tiene

	c.JSON(http.StatusOK, gin.H{
		"message":          "Lista de cotizaciones para tu negocio.",
		"user_id":          userID,
		"permisos_activos": perms,
		"data":             []string{"Cotización #1", "Cotización #2"},
	})
}
