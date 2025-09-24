package db

import (
	"fmt"

	"github.com/orgflow/orgflow-be/internal/logger"
	"github.com/orgflow/orgflow-be/internal/models"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// QueryManager handles query definition operations
type QueryManager struct {
	db *Database
}

// NewQueryManager creates a new query manager
func NewQueryManager(db *Database) *QueryManager {
	return &QueryManager{db: db}
}

// GetAllQueries retrieves all active query definitions
func (qm *QueryManager) GetAllQueries() ([]models.QueryDefinition, error) {
	var queries []models.QueryDefinition

	result := qm.db.Where("is_active = ?", true).
		Order("level ASC, created_at DESC").
		Find(&queries)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to fetch query definitions: %w", result.Error)
	}

	logger.Info("Retrieved query definitions", zap.Int("count", len(queries)))
	return queries, nil
}

// GetQuery retrieves a specific query definition by ID
func (qm *QueryManager) GetQuery(id string) (*models.QueryDefinition, error) {
	var query models.QueryDefinition

	result := qm.db.Where("id = ? AND is_active = ?", id, true).First(&query)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("query definition not found: %s", id)
		}
		return nil, fmt.Errorf("failed to fetch query definition: %w", result.Error)
	}

	return &query, nil
}

// GetQueriesByLevel retrieves queries filtered by level
func (qm *QueryManager) GetQueriesByLevel(level int) ([]models.QueryDefinition, error) {
	var queries []models.QueryDefinition

	result := qm.db.Where("level = ? AND is_active = ?", level, true).
		Order("created_at DESC").
		Find(&queries)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to fetch queries by level: %w", result.Error)
	}

	logger.Info("Retrieved queries by level",
		zap.Int("count", len(queries)),
		zap.Int("level", level))
	return queries, nil
}

// GetChildQueries retrieves child queries for a parent query
func (qm *QueryManager) GetChildQueries(parentID string) ([]models.QueryDefinition, error) {
	var queries []models.QueryDefinition

	result := qm.db.Where("parent_query_id = ? AND is_active = ?", parentID, true).
		Order("created_at DESC").
		Find(&queries)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to fetch child queries: %w", result.Error)
	}

	logger.Info("Retrieved child queries",
		zap.Int("count", len(queries)),
		zap.String("parent_id", parentID))
	return queries, nil
}

// CreateQuery creates a new query definition
func (qm *QueryManager) CreateQuery(query *models.QueryDefinition) error {
	// Validate required fields
	if query.ID == "" {
		return fmt.Errorf("query ID is required")
	}
	if query.Name == "" {
		return fmt.Errorf("query name is required")
	}
	if query.SQLTemplate == "" {
		return fmt.Errorf("SQL template is required")
	}

	// Check if query ID already exists
	var existing models.QueryDefinition
	result := qm.db.Where("id = ?", query.ID).First(&existing)
	if result.Error == nil {
		return fmt.Errorf("query with ID '%s' already exists", query.ID)
	}

	// Set defaults
	query.IsActive = true
	if query.Level == 0 && query.ParentQueryID != nil {
		// If level not set but has parent, try to determine level
		if parent, err := qm.GetQuery(*query.ParentQueryID); err == nil {
			query.Level = parent.Level + 1
		}
	}

	result = qm.db.Create(query)
	if result.Error != nil {
		return fmt.Errorf("failed to create query definition: %w", result.Error)
	}

	logger.Info("Created query definition",
		zap.String("name", query.Name),
		zap.String("id", query.ID))
	return nil
}

// UpdateQuery updates an existing query definition
func (qm *QueryManager) UpdateQuery(id string, updates *models.QueryDefinition) (*models.QueryDefinition, error) {
	// First, get the existing query
	existing, err := qm.GetQuery(id)
	if err != nil {
		return nil, err
	}

	// Update fields (only non-empty values)
	if updates.Name != "" {
		existing.Name = updates.Name
	}
	if updates.Description != "" {
		existing.Description = updates.Description
	}
	if updates.SQLTemplate != "" {
		existing.SQLTemplate = updates.SQLTemplate
	}
	if updates.Level != 0 {
		existing.Level = updates.Level
	}
	if updates.ParentQueryID != nil {
		existing.ParentQueryID = updates.ParentQueryID
	}
	if len(updates.Parameters) > 0 {
		existing.Parameters = updates.Parameters
	}
	if len(updates.ResultSchema) > 0 {
		existing.ResultSchema = updates.ResultSchema
	}
	if updates.CacheConfig.TTL != 0 {
		existing.CacheConfig = updates.CacheConfig
	}
	if updates.DrillDownConfig != nil {
		existing.DrillDownConfig = updates.DrillDownConfig
	}
	if updates.Visualization.Type != "" {
		existing.Visualization = updates.Visualization
	}
	if len(updates.Permissions) > 0 {
		existing.Permissions = updates.Permissions
	}
	// IsActive can be explicitly set to false
	existing.IsActive = updates.IsActive

	result := qm.db.Save(existing)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to update query definition: %w", result.Error)
	}

	logger.Info("Updated query definition",
		zap.String("name", existing.Name),
		zap.String("id", existing.ID))
	return existing, nil
}

// DeleteQuery soft deletes a query definition (sets is_active = false)
func (qm *QueryManager) DeleteQuery(id string) error {
	result := qm.db.Model(&models.QueryDefinition{}).
		Where("id = ?", id).
		Update("is_active", false)

	if result.Error != nil {
		return fmt.Errorf("failed to delete query definition: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("query definition not found: %s", id)
	}

	logger.Info("Deleted query definition", zap.String("id", id))
	return nil
}

// SearchQueries searches for queries by name or description
func (qm *QueryManager) SearchQueries(searchTerm string) ([]models.QueryDefinition, error) {
	var queries []models.QueryDefinition

	searchPattern := "%" + searchTerm + "%"

	result := qm.db.Where("is_active = ? AND (name ILIKE ? OR description ILIKE ?)",
		true, searchPattern, searchPattern).
		Order("level ASC, created_at DESC").
		Find(&queries)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to search query definitions: %w", result.Error)
	}

	logger.Info("Found queries matching search term",
		zap.Int("count", len(queries)),
		zap.String("search_term", searchTerm))
	return queries, nil
}
