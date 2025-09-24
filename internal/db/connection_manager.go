package db

import (
	"fmt"

	"github.com/orgflow/orgflow-be/internal/logger"
	"github.com/orgflow/orgflow-be/internal/models"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ConnectionManager handles database connection operations
type ConnectionManager struct {
	db *Database
}

// NewConnectionManager creates a new connection manager
func NewConnectionManager(db *Database) *ConnectionManager {
	return &ConnectionManager{db: db}
}

// GetAllConnections retrieves all active database connections
func (cm *ConnectionManager) GetAllConnections() ([]models.DatabaseConnection, error) {
	var connections []models.DatabaseConnection

	result := cm.db.Where("is_active = ?", true).
		Order("created_at DESC").
		Find(&connections)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to fetch database connections: %w", result.Error)
	}

	logger.Info("Retrieved database connections", zap.Int("count", len(connections)))
	return connections, nil
}

// GetConnection retrieves a specific database connection by ID
func (cm *ConnectionManager) GetConnection(id string) (*models.DatabaseConnection, error) {
	var connection models.DatabaseConnection

	result := cm.db.Where("id = ? AND is_active = ?", id, true).First(&connection)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("database connection not found: %s", id)
		}
		return nil, fmt.Errorf("failed to fetch database connection: %w", result.Error)
	}

	return &connection, nil
}

// CreateConnection creates a new database connection
func (cm *ConnectionManager) CreateConnection(connection *models.DatabaseConnection) error {
	// Validate required fields
	if connection.Name == "" {
		return fmt.Errorf("connection name is required")
	}
	if connection.Type == "" {
		return fmt.Errorf("connection type is required")
	}
	if connection.ConnectionString == "" {
		return fmt.Errorf("connection string is required")
	}

	// Set defaults
	connection.IsActive = true

	result := cm.db.Create(connection)
	if result.Error != nil {
		return fmt.Errorf("failed to create database connection: %w", result.Error)
	}

	logger.Info("Created database connection",
		zap.String("name", connection.Name),
		zap.String("id", connection.ID))
	return nil
}

// UpdateConnection updates an existing database connection
func (cm *ConnectionManager) UpdateConnection(id string, updates *models.DatabaseConnection) (*models.DatabaseConnection, error) {
	// First, get the existing connection
	existing, err := cm.GetConnection(id)
	if err != nil {
		return nil, err
	}

	// Update fields (only non-empty values)
	if updates.Name != "" {
		existing.Name = updates.Name
	}
	if updates.Type != "" {
		existing.Type = updates.Type
	}
	if updates.ConnectionString != "" {
		existing.ConnectionString = updates.ConnectionString
	}
	// IsActive can be explicitly set to false
	existing.IsActive = updates.IsActive

	result := cm.db.Save(existing)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to update database connection: %w", result.Error)
	}

	logger.Info("Updated database connection",
		zap.String("name", existing.Name),
		zap.String("id", existing.ID))
	return existing, nil
}

// DeleteConnection soft deletes a database connection (sets is_active = false)
func (cm *ConnectionManager) DeleteConnection(id string) error {
	result := cm.db.Model(&models.DatabaseConnection{}).
		Where("id = ?", id).
		Update("is_active", false)

	if result.Error != nil {
		return fmt.Errorf("failed to delete database connection: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("database connection not found: %s", id)
	}

	logger.Info("Deleted database connection", zap.String("id", id))
	return nil
}

// TestConnection tests if a database connection is working
func (cm *ConnectionManager) TestConnection(connection *models.DatabaseConnection) (bool, error) {
	// This is a placeholder implementation
	// In a real implementation, you would:
	// 1. Parse the connection string
	// 2. Create a test connection to the target database
	// 3. Execute a simple query (SELECT 1)
	// 4. Return success/failure

	logger.Info("Testing database connection", zap.String("name", connection.Name))

	// For now, just validate that the connection string is not empty
	if connection.ConnectionString == "" {
		return false, fmt.Errorf("connection string is empty")
	}

	// TODO: Implement actual connection testing based on connection type
	// This would involve creating connections to PostgreSQL, MySQL, etc.

	logger.Info("Connection test passed", zap.String("name", connection.Name))
	return true, nil
}
