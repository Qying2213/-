package api

import (
	"github.com/gin-gonic/gin"
)

// SetupRouter configures the Gin router
func SetupRouter(handler *Handler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.Default()

	// Enable CORS
	r.Use(corsMiddleware())

	// Serve static files (Vue build output)
	r.Static("/assets", "./web/assets")
	r.StaticFile("/", "./web/index.html")
	r.StaticFile("/vite.svg", "./web/vite.svg")

	// SPA fallback - serve index.html for all non-API routes
	r.NoRoute(func(c *gin.Context) {
		c.File("./web/index.html")
	})

	// API routes
	api := r.Group("/api")
	{
		api.POST("/upload", handler.UploadHandler)
		api.POST("/query", handler.QueryHandler)
		api.GET("/documents", handler.ListDocumentsHandler)
		api.GET("/stats", handler.StatsHandler)
	}

	return r
}

// corsMiddleware handles CORS
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
