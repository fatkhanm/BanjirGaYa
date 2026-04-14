package api

import (
	"github.com/banjirGaYa/backend/internal/api/handlers"
	"github.com/banjirGaYa/backend/internal/services"
	"github.com/banjirGaYa/backend/pkg/config"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(cfg *config.Config, db *pgxpool.Pool) *gin.Engine {
	gin.SetMode(cfg.GinMode)

	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())
	r.Use(corsMiddleware())

	// Shared dependencies
	usageSvc       := services.NewUsageService(db, cfg.FreeLimit)
	floodHandler   := handlers.NewFloodHandler(services.NewDefaultEngine(db), usageSvc)
	inariskHandler := handlers.NewInaRiskHandler(services.NewInaRiskImporter(db))
	usageHandler   := handlers.NewUsageHandler(usageSvc)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", handlers.Health)

		flood := v1.Group("/flood")
		{
			flood.POST("/analyze", floodHandler.Analyze)
		}

		inarisk := v1.Group("/inarisk")
		{
			inarisk.POST("/import", inariskHandler.StartImport)
			inarisk.GET("/import/:job_id", inariskHandler.GetImportStatus)
		}

		usage := v1.Group("/usage")
		{
			usage.GET("/status", usageHandler.Status)
		}
	}

	return r
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
