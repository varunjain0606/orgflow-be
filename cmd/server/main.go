package main

import (
	"github.com/gin-gonic/gin"
	"github.com/orgflow/orgflow-be/internal/api"
	"github.com/orgflow/orgflow-be/internal/config"
	"github.com/orgflow/orgflow-be/internal/db"
	"github.com/orgflow/orgflow-be/internal/logger"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	if err := logger.InitLogger(cfg.Environment); err != nil {
		panic("Failed to initialize logger: " + err.Error())
	}
	defer logger.Sync()

	logger.Info("Starting OrgFlow Backend",
		zap.String("environment", cfg.Environment),
		zap.String("port", cfg.Port),
	)

	// Initialize database (optional for testing)
	var database *db.Database
	if cfg.DatabaseURL != "" {
		var err error
		database, err = db.NewDatabase(cfg.DatabaseURL)
		if err != nil {
			logger.Warn("Database connection failed, running without database",
				zap.Error(err),
			)
		} else {
			defer database.Close()
			logger.Info("Database connected successfully")
		}
	} else {
		logger.Info("No database URL provided, running in read-only mode")
	}

	// Setup Gin router
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Setup API routes
	api.SetupRoutes(router, database)

	// Start server
	port := cfg.Port
	if port == "" {
		port = "8080"
	}

	logger.Info("Server starting",
		zap.String("port", port),
		zap.String("health_check", "http://localhost:"+port+"/api/v1/health"),
	)

	if err := router.Run(":" + port); err != nil {
		logger.Fatal("Failed to start server", zap.Error(err))
	}
}
