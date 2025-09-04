package server

import (
	"log"
	"net/http"
	"rewards-engine/internal/handlers"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	transactionHandler *handlers.TransactionHandler,
	pointsHandler *handlers.PointsHandler,
	healthHandler *handlers.HealthHandler,
	adminHandler *handlers.AdminHandler,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	
	router := gin.New()

	router.Use(LoggingMiddleware())
	router.Use(ErrorHandlingMiddleware())
	router.Use(CORSMiddleware())
	router.Use(gin.Recovery())

	// Handle both direct and proxy paths
	router.Static("/static", "../../static")
	router.Static("/proxy/8081/static", "../../static")
	router.StaticFile("/", "../../static/index.html")
	router.StaticFile("/proxy/8081/", "../../static/index.html")

	api := router.Group("/api/v1")
	{
		api.POST("/transactions", transactionHandler.ProcessTransaction)
		api.GET("/transactions/:id", transactionHandler.GetTransaction)

		api.GET("/customers/:customerId/points", pointsHandler.GetPointsBalance)
		api.GET("/customers/:customerId/points/history", pointsHandler.GetPointsHistory)

		admin := api.Group("/admin")
		{
			admin.GET("/categories", adminHandler.GetCategories)
			admin.GET("/tiers", adminHandler.GetTiers)
			admin.PUT("/categories/:id", adminHandler.UpdateCategory)
		}
	}

	router.GET("/health", healthHandler.Health)
	router.GET("/ready", healthHandler.Ready)

	return router
}

func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		log.Printf("[%s] %s %s %d %v", method, path, clientIP, statusCode, latency)
	}
}

func ErrorHandlingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			log.Printf("Request error: %v", err)

			if !c.Writer.Written() {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			}
		}
	}
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Header("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}