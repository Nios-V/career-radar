package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Pinger es lo único que /health necesita de la base de datos.
// *pgxpool.Pool la cumple; en los tests se usa una implementación falsa.
type Pinger interface {
	Ping(ctx context.Context) error
}

func NewRouter(db Pinger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery()) // responde 500 en panics
	r.Use(requestLogger())

	api := r.Group("/api")
	api.GET("/health", health(db))

	return r
}

func health(db Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			slog.WarnContext(ctx, "health: la base de datos no responde", "error", err)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
}
