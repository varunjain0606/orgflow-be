package models

import (
	"time"
)

// User represents a user in the system
type User struct {
	ID        string    `json:"id" gorm:"primaryKey;type:varchar(255);default:gen_random_uuid()"`
	Username  string    `json:"username" gorm:"uniqueIndex;not null"`
	Password  string    `json:"-" gorm:"not null"` // Never serialize password
	Name      string    `json:"name" gorm:"not null"`
	Email     string    `json:"email" gorm:"not null"`
	Role      string    `json:"role" gorm:"not null"`
	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime"`
}

// Organization represents an organizational unit
type Organization struct {
	ID          string                 `json:"id" gorm:"primaryKey;type:varchar(255);default:gen_random_uuid()"`
	Name        string                 `json:"name" gorm:"not null"`
	Description *string                `json:"description"`
	ParentID    *string                `json:"parentId"`
	Level       int                    `json:"level" gorm:"default:0"`
	Path        string                 `json:"path" gorm:"not null"`
	LeaderID    *string                `json:"leaderId"`
	Budget      *int                   `json:"budget"` // In cents
	TeamSize    int                    `json:"teamSize" gorm:"default:0"`
	Location    *string                `json:"location"`
	Status      string                 `json:"status" gorm:"default:active"`
	Metadata    map[string]interface{} `json:"metadata" gorm:"type:jsonb"`
	CreatedAt   time.Time              `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt   time.Time              `json:"updatedAt" gorm:"autoUpdateTime"`

	// Relations
	Parent   *Organization  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []Organization `json:"children,omitempty" gorm:"foreignKey:ParentID"`
	Leader   *User          `json:"leader,omitempty" gorm:"foreignKey:LeaderID"`
}

// Project represents a project within an organization
type Project struct {
	ID             string     `json:"id" gorm:"primaryKey;type:varchar(255);default:gen_random_uuid()"`
	Name           string     `json:"name" gorm:"not null"`
	Description    *string    `json:"description"`
	OrganizationID string     `json:"organizationId" gorm:"not null"`
	Status         string     `json:"status" gorm:"default:active"`
	Budget         *int       `json:"budget"`
	StartDate      *time.Time `json:"startDate"`
	EndDate        *time.Time `json:"endDate"`
	CreatedAt      time.Time  `json:"createdAt" gorm:"autoCreateTime"`

	// Relations
	Organization Organization `json:"organization" gorm:"foreignKey:OrganizationID"`
}

// OrganizationMember represents membership in an organization
type OrganizationMember struct {
	ID             string    `json:"id" gorm:"primaryKey;type:varchar(255);default:gen_random_uuid()"`
	UserID         string    `json:"userId" gorm:"not null"`
	OrganizationID string    `json:"organizationId" gorm:"not null"`
	Role           string    `json:"role" gorm:"not null"`
	IsActive       bool      `json:"isActive" gorm:"default:true"`
	JoinedAt       time.Time `json:"joinedAt" gorm:"autoCreateTime"`

	// Relations
	User         User         `json:"user" gorm:"foreignKey:UserID"`
	Organization Organization `json:"organization" gorm:"foreignKey:OrganizationID"`
}

// DatabaseConnection represents an external database connection
type DatabaseConnection struct {
	ID               string    `json:"id" gorm:"primaryKey;type:varchar(255);default:gen_random_uuid()"`
	Name             string    `json:"name" gorm:"not null"`
	Type             string    `json:"type" gorm:"not null"`
	ConnectionString string    `json:"connectionString" gorm:"not null"`
	IsActive         bool      `json:"isActive" gorm:"default:true"`
	CreatedAt        time.Time `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt        time.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

// QueryDefinition represents a stored query
type QueryDefinition struct {
	ID              string                 `json:"id" gorm:"primaryKey;type:varchar(255)"`
	Name            string                 `json:"name" gorm:"not null"`
	Description     string                 `json:"description" gorm:"default:''"`
	Level           int                    `json:"level" gorm:"default:0"`
	ParentQueryID   *string                `json:"parentQueryId"`
	SQLTemplate     string                 `json:"sqlTemplate" gorm:"not null"`
	Parameters      []QueryParameter       `json:"parameters" gorm:"type:jsonb"`
	ResultSchema    map[string]interface{} `json:"resultSchema" gorm:"type:jsonb"`
	CacheConfig     CacheConfig            `json:"cacheConfig" gorm:"type:jsonb"`
	DrillDownConfig *DrillDownConfig       `json:"drillDownConfig" gorm:"type:jsonb"`
	Visualization   VisualizationConfig    `json:"visualization" gorm:"type:jsonb"`
	Permissions     []string               `json:"permissions" gorm:"type:jsonb"`
	IsActive        bool                   `json:"isActive" gorm:"default:true"`
	CreatedAt       time.Time              `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt       time.Time              `json:"updatedAt" gorm:"autoUpdateTime"`
}

// QueryParameter represents a parameter for a query
type QueryParameter struct {
	Name         string      `json:"name"`
	Type         string      `json:"type"`
	Required     bool        `json:"required"`
	DefaultValue interface{} `json:"defaultValue,omitempty"`
	Description  string      `json:"description,omitempty"`
}

// CacheConfig represents caching configuration
type CacheConfig struct {
	TTL int    `json:"ttl"`
	Key string `json:"key"`
}

// DrillDownConfig represents drill-down configuration
type DrillDownConfig struct {
	Enabled       bool     `json:"enabled"`
	ChildQueryIDs []string `json:"childQueryIds"`
	TriggerColumn string   `json:"triggerColumn,omitempty"`
}

// VisualizationConfig represents visualization configuration
type VisualizationConfig struct {
	Type   string                 `json:"type"`
	Config map[string]interface{} `json:"config"`
}

// QueryResult represents the result of a query execution
type QueryResult struct {
	QueryID  string        `json:"queryId"`
	Data     interface{}   `json:"data"`
	Metadata QueryMetadata `json:"metadata"`
}

// QueryMetadata represents metadata about query execution
type QueryMetadata struct {
	ExecutionTime      int      `json:"executionTime"`
	RowCount           int      `json:"rowCount"`
	Cached             bool     `json:"cached"`
	CacheKey           string   `json:"cacheKey,omitempty"`
	DrillDownAvailable bool     `json:"drillDownAvailable"`
	ChildQueries       []string `json:"childQueries,omitempty"`
}
