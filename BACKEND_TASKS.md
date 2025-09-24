# OrgFlow Backend (Go) - Development Tasks

## Current Status
✅ **Completed:**
- Go project structure with Gin framework
- Zap logging integration (structured logging)
- Database connection management CRUD operations
- Query definition CRUD operations  
- Middleware architecture (auth, CORS, security, rate limiting)
- GORM models and database layer
- OpenAPI specification
- Docker configuration
- Git repository setup

## Immediate Tasks (Priority 1)

### 1. **Fix Build and Dependencies**
```bash
cd /Users/vjain/go/src/github.com/orgflow/orgflow-be
go mod tidy
go build -o bin/server cmd/server/main.go
```
- Ensure all imports are correct
- Test compilation
- Fix any missing dependencies

### 2. **Git Repository Setup**
```bash
git add .
git commit -m "feat: initial Go backend with Zap logging and CRUD operations"
git remote add origin https://github.com/varunjain0606/orgflow-be.git
git branch -M main
git push -u origin main
```

### 3. **Environment Configuration**
Create `.env` file:
```env
ENVIRONMENT=development
PORT=8081
DATABASE_URL=postgres://agent:password@localhost:5433/orgflow_admin?sslmode=disable
REDIS_URL=redis://localhost:6380
LOG_LEVEL=debug
```

## Core Development Tasks (Priority 2)

### 4. **Database Infrastructure Setup**
- **PostgreSQL & Redis**: Set up Docker containers
- **Connection Testing**: Implement actual database connection testing in `TestConnection()`
- **Migration System**: Add database migration management
- **Seed Data**: Create initial data seeding for development

### 5. **Query Execution Engine** 
**File**: `internal/query/executor.go`
```go
// Implement the core query execution logic
type QueryExecutor struct {
    connectionManager *db.ConnectionManager
    queryManager      *db.QueryManager
    cache            *redis.Client
}

// Key methods to implement:
- ExecuteQuery(queryID, connectionID string, params map[string]interface{}) 
- ProcessSQLTemplate(template string, params map[string]interface{})
- CacheResults(queryID string, results interface{}, ttl time.Duration)
- GetCachedResults(queryID string) (interface{}, bool)
```

### 6. **Authentication & Authorization**
**File**: `internal/auth/jwt.go`
```go
// Implement JWT token validation
- ValidateJWT(token string) (*UserClaims, error)
- GenerateJWT(user *models.User) (string, error)
- RefreshToken(refreshToken string) (string, error)
```

**File**: `internal/auth/rbac.go` 
```go
// Role-based access control
- CheckPermission(userID, resource, action string) bool
- GetUserRoles(userID string) ([]string, error)
```

### 7. **External API Integrations**
**Directory**: `internal/integrations/`

**GitLab Integration** (`gitlab.go`):
```go
type GitLabClient struct {
    baseURL string
    token   string
}
- GetProjects() ([]Project, error)
- GetProjectMembers(projectID string) ([]Member, error)
- GetCommits(projectID string) ([]Commit, error)
```

**Slack Integration** (`slack.go`):
```go
type SlackClient struct {
    token string
}
- GetChannels() ([]Channel, error)
- GetUsers() ([]User, error)
- GetMessages(channelID string) ([]Message, error)
```

**Outlook Integration** (`outlook.go`):
```go
type OutlookClient struct {
    clientID     string
    clientSecret string
}
- GetCalendarEvents() ([]Event, error)
- GetEmails() ([]Email, error)
```

### 8. **Caching Layer**
**File**: `internal/cache/redis.go`
```go
type CacheManager struct {
    client *redis.Client
}
- Set(key string, value interface{}, ttl time.Duration) error
- Get(key string) (interface{}, error)
- Delete(key string) error
- InvalidatePattern(pattern string) error
```

### 9. **WebSocket Support**
**File**: `internal/websocket/hub.go`
```go
type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
}
- HandleWebSocket(c *gin.Context)
- BroadcastUpdate(message interface{})
```

## API Endpoints to Complete (Priority 3)

### 10. **Query Execution API**
- `POST /api/v1/queries/:id/execute` - Execute query with parameters
- `GET /api/v1/queries/:id/results` - Get cached results
- `POST /api/v1/queries/:id/drill-down` - Drill down functionality

### 11. **External Integration APIs**
- `GET /api/v1/integrations/gitlab/projects`
- `GET /api/v1/integrations/slack/channels`  
- `GET /api/v1/integrations/outlook/calendar`
- `POST /api/v1/integrations/people/search`

### 12. **Analytics & Monitoring APIs**
- `GET /api/v1/analytics/query-performance`
- `GET /api/v1/analytics/usage-stats`
- `GET /api/v1/health/detailed` - Detailed health check

## Testing & Quality (Priority 4)

### 13. **Unit Tests**
```bash
# Create test files
internal/db/connection_manager_test.go
internal/db/query_manager_test.go
internal/auth/jwt_test.go
```

### 14. **Integration Tests**
```bash
# API endpoint tests
internal/api/routes_test.go
# Database integration tests  
internal/db/integration_test.go
```

### 15. **Performance Testing**
- Load testing with concurrent requests
- Database query optimization
- Memory usage profiling

## Deployment & DevOps (Priority 5)

### 16. **Docker & Docker Compose**
- Optimize Dockerfile for production
- Multi-stage builds
- Health checks in containers

### 17. **Configuration Management**
- Environment-specific configs
- Secret management
- Feature flags

### 18. **Monitoring & Observability**
- Prometheus metrics
- Structured logging with correlation IDs
- Error tracking integration

## File Structure Reference
```
orgflow-be/
├── cmd/server/main.go              ✅ Done
├── internal/
│   ├── api/routes.go              ✅ Done  
│   ├── auth/                      🔄 TODO
│   ├── cache/                     🔄 TODO
│   ├── config/config.go           ✅ Done
│   ├── db/                        ✅ Done
│   ├── integrations/              🔄 TODO
│   ├── logger/logger.go           ✅ Done
│   ├── middleware/middleware.go   ✅ Done
│   ├── models/models.go           ✅ Done
│   ├── query/                     🔄 TODO
│   └── websocket/                 🔄 TODO
├── api/openapi.yaml               ✅ Done
├── docker-compose.yml             ✅ Done
├── Dockerfile                     ✅ Done
├── go.mod                         ✅ Done
└── Makefile                       ✅ Done
```

## Key Dependencies Already Added
```go
github.com/gin-gonic/gin          // HTTP framework
go.uber.org/zap                   // Structured logging  
gorm.io/gorm                      // ORM
gorm.io/driver/postgres           // PostgreSQL driver
github.com/go-redis/redis/v8      // Redis client (to add)
github.com/golang-jwt/jwt/v4      // JWT tokens (to add)
github.com/gorilla/websocket      // WebSocket (to add)
```

## Environment Variables
```env
# Server
ENVIRONMENT=development|production
PORT=8081

# Database  
DATABASE_URL=postgres://user:pass@host:port/db?sslmode=disable
REDIS_URL=redis://host:port

# Logging
LOG_LEVEL=debug|info|warn|error

# External APIs
GITLAB_TOKEN=your_gitlab_token
SLACK_TOKEN=your_slack_token  
OUTLOOK_CLIENT_ID=your_outlook_client_id
OUTLOOK_CLIENT_SECRET=your_outlook_secret

# Security
JWT_SECRET=your_jwt_secret
JWT_EXPIRY=24h
```

## Next Steps
1. **Immediate**: Fix build, commit to Git
2. **Week 1**: Complete query execution engine
3. **Week 2**: Add authentication and external integrations
4. **Week 3**: WebSocket support and caching
5. **Week 4**: Testing and optimization

## Notes
- All logging uses Zap with structured fields
- Database operations use GORM with proper error handling
- API responses follow consistent JSON structure
- Middleware handles CORS, auth, rate limiting, security headers
- Configuration is environment-based with sensible defaults
