package auth

import (
	"crypto/rsa"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var (
	publicKey *rsa.PublicKey
)

// LoadPublicKey carga la clave pública desde el archivo public.pem.
func LoadPublicKey(path string) error {
	keyBytes, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("error al leer la clave pública: %w", err)
	}

	publicKey, err = jwt.ParseRSAPublicKeyFromPEM(keyBytes)
	if err != nil {
		return fmt.Errorf("error al parsear la clave pública RSA: %w", err)
	}
	return nil
}

// AuthMiddleware es la función crítica que valida el JWT en cada petición.
// Almacena los permisos (perms) en el contexto de Gin.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Falta el token de autorización"})
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Formato de token no válido"})
			return
		}

		tokenString := parts[1]

		// 1. Parsear y Validar la Firma con la clave pública
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
				return nil, fmt.Errorf("método de firma inesperado: %v", token.Header["alg"])
			}
			return publicKey, nil // Usa la llave pública cargada
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token inválido o expirado", "details": err.Error()})
			return
		}

		// 2. Extraer los permisos (la lógica de negocio)
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Estructura de claims inválida"})
			return
		}

		perms, ok := claims["perms"].([]interface{})
		if !ok {
			perms = []interface{}{} // Si no hay permisos, es un array vacío
		}

		// Almacenar el UserID y los Permisos en el contexto para uso posterior
		c.Set("user_id", claims["sub"])
		c.Set("user_perms", perms)

		c.Next() // Permitir que la petición continúe al handler
	}
}

// HasPermission es una utilidad para verificar si el usuario tiene un permiso específico.
func HasPermission(c *gin.Context, requiredPerm string) bool {
	perms, exists := c.Get("user_perms")
	if !exists {
		return false
	}

	// Convertir []interface{} a []string para una verificación más fácil
	permsSlice, ok := perms.([]interface{})
	if !ok {
		return false
	}

	for _, p := range permsSlice {
		if perm, ok := p.(string); ok && perm == requiredPerm {
			return true
		}
	}
	return false
}
