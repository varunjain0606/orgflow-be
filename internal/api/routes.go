package api

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/orgflow/orgflow-be/internal/db"
	"github.com/orgflow/orgflow-be/internal/middleware"
	"github.com/orgflow/orgflow-be/internal/models"
)

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine, database *db.Database) {
	// Global middleware
	router.Use(middleware.RequestLoggingMiddleware())
	router.Use(middleware.SecurityHeadersMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(gin.Recovery())
	router.Use(middleware.RateLimitMiddleware())

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Health check
		v1.GET("/health", healthHandler(database))
		v1.GET("/status", statusHandler(database))

		// Database connections
		dbRoutes := v1.Group("/databases")
		{
			dbRoutes.GET("", getDatabaseConnections(database))
			dbRoutes.POST("", createDatabaseConnection(database))
			dbRoutes.PUT("/:id", updateDatabaseConnection(database))
			dbRoutes.DELETE("/:id", deleteDatabaseConnection(database))
			dbRoutes.POST("/:id/test", testDatabaseConnection(database))
		}

		// Query system
		queryRoutes := v1.Group("/queries")
		{
			queryRoutes.GET("", getQueries(database))
			queryRoutes.POST("", createQuery(database))
			queryRoutes.GET("/:id", getQuery(database))
			queryRoutes.PUT("/:id", updateQuery(database))
			queryRoutes.DELETE("/:id", deleteQuery(database))
			queryRoutes.POST("/:id/execute", executeQuery(database))
			queryRoutes.POST("/search", searchQueries(database))
		}

		// External integrations (placeholder)
		integrationRoutes := v1.Group("/integrations")
		{
			integrationRoutes.GET("/gitlab/projects", getGitLabProjects())
			integrationRoutes.GET("/slack/channels", getSlackChannels())
			integrationRoutes.GET("/outlook/calendar", getOutlookCalendar())
			integrationRoutes.POST("/people/search", searchPeople())
		}
	}

	// WebSocket endpoint
	router.GET("/ws/v1/updates", handleWebSocket())
}

// corsMiddleware adds CORS headers

// healthHandler returns the health status
func healthHandler(db *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		response := gin.H{
			"status": "healthy",
			"mode":   "read-only external database access",
		}

		if db != nil {
			if err := db.Health(); err != nil {
				response["status"] = "degraded"
				response["database"] = "disconnected"
				response["error"] = err.Error()
				c.JSON(http.StatusOK, response) // Still return 200 for basic health
				return
			}
			response["database"] = "connected"
		} else {
			response["database"] = "not configured"
		}

		c.JSON(http.StatusOK, response)
	}
}

// statusHandler returns detailed system status
func statusHandler(db *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Get actual connection count and WebSocket clients
		c.JSON(http.StatusOK, gin.H{
			"status":           "healthy",
			"mode":             "read-only external database access",
			"connections":      0,
			"websocketClients": 0,
		})
	}
}

// Database connection handlers
func getDatabaseConnections(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		connManager := db.NewConnectionManager(database)
		connections, err := connManager.GetAllConnections()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		// Filter out connection strings unless explicitly requested
		includeConnectionStrings := c.Query("includeConnectionStrings") == "true"

		var response []gin.H
		for _, conn := range connections {
			connData := gin.H{
				"id":        conn.ID,
				"name":      conn.Name,
				"type":      conn.Type,
				"isActive":  conn.IsActive,
				"createdAt": conn.CreatedAt,
				"updatedAt": conn.UpdatedAt,
			}
			if includeConnectionStrings {
				connData["connectionString"] = conn.ConnectionString
			}
			response = append(response, connData)
		}

		c.JSON(http.StatusOK, gin.H{
			"success":     true,
			"connections": response,
		})
	}
}

func createDatabaseConnection(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		var req struct {
			Name             string `json:"name" binding:"required"`
			Type             string `json:"type" binding:"required"`
			ConnectionString string `json:"connectionString" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		connection := &models.DatabaseConnection{
			Name:             req.Name,
			Type:             req.Type,
			ConnectionString: req.ConnectionString,
		}

		connManager := db.NewConnectionManager(database)
		if err := connManager.CreateConnection(connection); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"success":      true,
			"message":      fmt.Sprintf("Database connection '%s' created successfully", connection.Name),
			"connectionId": connection.ID,
		})
	}
}

func updateDatabaseConnection(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "Connection ID is required",
			})
			return
		}

		var req struct {
			Name             string `json:"name"`
			Type             string `json:"type"`
			ConnectionString string `json:"connectionString"`
			IsActive         bool   `json:"isActive"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		updates := &models.DatabaseConnection{
			Name:             req.Name,
			Type:             req.Type,
			ConnectionString: req.ConnectionString,
			IsActive:         req.IsActive,
		}

		connManager := db.NewConnectionManager(database)
		updated, err := connManager.UpdateConnection(id, updates)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":    true,
			"message":    "Database connection updated successfully",
			"connection": updated,
		})
	}
}

func deleteDatabaseConnection(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "Connection ID is required",
			})
			return
		}

		connManager := db.NewConnectionManager(database)
		if err := connManager.DeleteConnection(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Database connection deleted successfully",
		})
	}
}

func testDatabaseConnection(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "Connection ID is required",
			})
			return
		}

		connManager := db.NewConnectionManager(database)
		connection, err := connManager.GetConnection(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		isConnected, err := connManager.TestConnection(connection)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success":   false,
				"connected": false,
				"error":     err.Error(),
			})
			return
		}

		message := "Connection successful"
		if !isConnected {
			message = "Connection failed"
		}

		c.JSON(http.StatusOK, gin.H{
			"success":   true,
			"connected": isConnected,
			"message":   message,
		})
	}
}

// Query definition handlers
func getQueries(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		queryManager := db.NewQueryManager(database)
		queries, err := queryManager.GetAllQueries()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"queries": queries,
		})
	}
}

func createQuery(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		var query models.QueryDefinition
		if err := c.ShouldBindJSON(&query); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		queryManager := db.NewQueryManager(database)
		if err := queryManager.CreateQuery(&query); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"success": true,
			"message": "Query created successfully",
			"queryId": query.ID,
		})
	}
}

func getQuery(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "Query ID is required",
			})
			return
		}

		queryManager := db.NewQueryManager(database)
		query, err := queryManager.GetQuery(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"query":   query,
		})
	}
}

func updateQuery(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "Query ID is required",
			})
			return
		}

		var updates models.QueryDefinition
		if err := c.ShouldBindJSON(&updates); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		queryManager := db.NewQueryManager(database)
		updated, err := queryManager.UpdateQuery(id, &updates)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Query updated successfully",
			"query":   updated,
		})
	}
}

func deleteQuery(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "Query ID is required",
			})
			return
		}

		queryManager := db.NewQueryManager(database)
		if err := queryManager.DeleteQuery(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Query deleted successfully",
		})
	}
}

func executeQuery(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		id := c.Param("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "Query ID is required",
			})
			return
		}

		var req struct {
			ConnectionID string                 `json:"connectionId" binding:"required"`
			Parameters   map[string]interface{} `json:"parameters"`
			ForceRefresh bool                   `json:"forceRefresh"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		// TODO: Implement actual query execution
		// This would involve:
		// 1. Get the query definition
		// 2. Get the target database connection
		// 3. Process SQL template with parameters
		// 4. Execute the query
		// 5. Return results with metadata

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"result": gin.H{
				"queryId": id,
				"data":    []interface{}{}, // Empty for now
				"metadata": gin.H{
					"executionTime":      0,
					"rowCount":           0,
					"cached":             false,
					"drillDownAvailable": false,
				},
			},
			"message": "Query execution not yet implemented",
		})
	}
}

func searchQueries(database *db.Database) gin.HandlerFunc {
	return func(c *gin.Context) {
		if database == nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"success": false,
				"error":   "Database not available",
			})
			return
		}

		searchTerm := c.Query("q")
		if searchTerm == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"error":   "Search term 'q' is required",
			})
			return
		}

		queryManager := db.NewQueryManager(database)
		queries, err := queryManager.SearchQueries(searchTerm)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"error":   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"queries": queries,
			"count":   len(queries),
		})
	}
}

func getGitLabProjects() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Get GitLab projects - TODO"})
	}
}

func getSlackChannels() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Get Slack channels - TODO"})
	}
}

func getOutlookCalendar() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Get Outlook calendar - TODO"})
	}
}

func searchPeople() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Search people - TODO"})
	}
}

func handleWebSocket() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "WebSocket handler - TODO"})
	}
}
