package httpapi

import "github.com/gin-gonic/gin"

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// respondError escribe el formato de error uniforme de la API y corta la cadena de handlers:
//
//	{ "error": { "code": "not_found", "message": "la skill 42 no existe" } }
//
// `code` es estable (el frontend puede decidir según él); `message` es para humanos.
//
//nolint:unused // borra este comentario cuando lo uses en tu primer handler
func respondError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": apiError{Code: code, Message: message}})
}
