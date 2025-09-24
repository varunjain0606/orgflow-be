# OrgFlow Backend (Go)

Enterprise organizational analytics platform backend built with Go, Gin, and GORM.

## 🚀 Quick Start

### Prerequisites
- Go 1.21+
- PostgreSQL 15+
- Redis 7+
- Docker & Docker Compose (optional)

### Installation

1. **Clone the repository**
```bash
git clone https://github.com/varunjain0606/orgflow-be.git
cd orgflow-be
```

2. **Install dependencies**
```bash
go mod tidy
```

3. **Set up environment**
```bash
cp .env.example .env
# Edit .env with your configuration
```

4. **Run with Docker (Recommended)**
```bash
# Start PostgreSQL and Redis
docker-compose up -d postgres redis

# Run the backend
go run cmd/server/main.go
```

5. **Or run manually**
```bash
# Set environment variables
export DATABASE_URL="postgres://agent:password@localhost:5433/orgflow_admin?sslmode=disable"
export REDIS_URL="redis://localhost:6380"
export PORT=8081

# Run the server
go run cmd/server/main.go
```

## 📋 API Documentation

### Base URL
```
http://localhost:8081/api/v1
```

### Health Check
```bash
curl http://localhost:8081/api/v1/health
```

### Database Connections
```bash
# Get all connections
GET /api/v1/databases

# Create connection
POST /api/v1/databases
{
  "name": "Production DB",
  "type": "postgresql",
  "connectionString": "postgres://user:pass@host:port/db"
}

# Test connection
POST /api/v1/databases/:id/test
```

### Query Management
```bash
# Get all queries
GET /api/v1/queries

# Execute query
POST /api/v1/execute/:id
{
  "connectionId": "conn-123",
  "parameters": {"param1": "value1"},
  "forceRefresh": false
}
```

## 🏗️ Architecture

### Project Structure
```
orgflow-be/
├── cmd/server/main.go              # Application entry point
├── internal/
│   ├── api/routes.go              # HTTP routes and handlers
│   ├── auth/                      # Authentication & authorization
│   ├── cache/                     # Redis caching layer
│   ├── config/config.go           # Configuration management
│   ├── db/                        # Database layer (GORM)
│   ├── integrations/              # External API integrations
│   ├── logger/logger.go           # Zap structured logging
│   ├── middleware/middleware.go   # HTTP middleware
│   ├── models/models.go           # Database models
│   ├── query/                     # Query execution engine
│   └── websocket/                 # Real-time updates
├── api/openapi.yaml               # API specification
├── docker-compose.yml             # Development services
├── Dockerfile                     # Container build
└── Makefile                       # Build automation
```

### Key Features
- **RESTful API** with Gin framework
- **Structured Logging** with Zap
- **Database ORM** with GORM
- **Authentication** with JWT tokens
- **Real-time Updates** via WebSocket
- **Caching** with Redis
- **External Integrations** (GitLab, Slack, Outlook)
- **Comprehensive Middleware** (CORS, Auth, Rate Limiting)

## 🔧 Development

### Build
```bash
# Build binary
go build -o bin/server cmd/server/main.go

# Run tests
go test ./...

# Run with hot reload (install air first)
air
```

### Database Migrations
```bash
# Auto-migration runs on startup
# Manual migration (if needed)
go run cmd/migrate/main.go
```

### Environment Variables
```env
# Server Configuration
ENVIRONMENT=development
PORT=8081

# Database
DATABASE_URL=postgres://agent:password@localhost:5433/orgflow_admin?sslmode=disable
REDIS_URL=redis://localhost:6380

# Logging
LOG_LEVEL=debug

# External APIs
GITLAB_TOKEN=your_gitlab_token
SLACK_TOKEN=your_slack_token
OUTLOOK_CLIENT_ID=your_outlook_client_id
OUTLOOK_CLIENT_SECRET=your_outlook_secret

# Security
JWT_SECRET=your_jwt_secret
JWT_EXPIRY=24h
```

## 🐳 Docker Development

### Services
```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f backend

# Stop services
docker-compose down
```

### Service Ports
- **Backend**: http://localhost:8081
- **PostgreSQL**: localhost:5433
- **Redis**: localhost:6380

## 🧪 Testing

### Unit Tests
```bash
go test ./internal/...
```

### Integration Tests
```bash
go test -tags=integration ./...
```

### API Testing
```bash
# Using curl
curl -X GET http://localhost:8081/api/v1/health

# Using httpie
http GET localhost:8081/api/v1/health
```

## 📊 Monitoring

### Health Endpoints
- `/api/v1/health` - Basic health check
- `/api/v1/status` - Detailed system status

### Logging
- Structured JSON logs with Zap
- Configurable log levels
- Request correlation IDs

### Metrics (Planned)
- Prometheus metrics endpoint
- Query performance tracking
- API response times

## 🔐 Security

### Authentication
- JWT token-based authentication
- Role-based access control (RBAC)
- Token refresh mechanism

### Security Headers
- CORS configuration
- Security headers middleware
- Rate limiting

### Best Practices
- Input validation
- SQL injection prevention (GORM)
- Secure configuration management

## 🚀 Deployment

### Production Build
```bash
# Build optimized binary
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/server cmd/server/main.go

# Build Docker image
docker build -t orgflow-be:latest .
```

### Environment Setup
- Use environment-specific configuration
- Secure secret management
- Database connection pooling
- Redis clustering (for scale)

## 📚 API Reference

Full API documentation is available in `api/openapi.yaml` and can be viewed with:
- Swagger UI
- Postman
- Insomnia

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

### Code Style
- Follow Go conventions
- Use `gofmt` for formatting
- Add comments for exported functions
- Write meaningful commit messages

## 📝 Development Tasks

See `BACKEND_TASKS.md` for detailed development roadmap and tasks.

## 🔗 Related Projects

- **Frontend**: [OrgFlow React App](../client/) - React frontend application
- **Documentation**: [Project Docs](../docs/) - Comprehensive project documentation

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🆘 Support

- **Issues**: [GitHub Issues](https://github.com/varunjain0606/orgflow-be/issues)
- **Discussions**: [GitHub Discussions](https://github.com/varunjain0606/orgflow-be/discussions)
- **Documentation**: See `BACKEND_TASKS.md` for detailed development guide
