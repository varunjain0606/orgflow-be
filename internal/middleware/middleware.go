package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware handles JWT token validation and user context
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip auth for health checks and public endpoints
		if strings.HasPrefix(c.Request.URL.Path, "/api/v1/health") ||
			strings.HasPrefix(c.Request.URL.Path, "/api/v1/public") {
			c.Next()
			return
		}

		// Extract token from Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Authorization header required",
			})
			c.Abort()
			return
		}

		// Validate Bearer token format
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		token := tokenParts[1]

		// TODO: Implement JWT validation
		// For now, just check if token exists
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   "Invalid token",
			})
			c.Abort()
			return
		}

		// TODO: Parse JWT and extract user info
		// Set user context for downstream handlers
		c.Set("userID", "user-123")                  // Placeholder
		c.Set("orgID", "org-456")                    // Placeholder
		c.Set("roles", []string{"admin", "analyst"}) // Placeholder

		c.Next()
	}
}

// RoleBasedAccessControl checks if user has required permissions
func RoleBasedAccessControl(requiredRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRoles, exists := c.Get("roles")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "User roles not found",
			})
			c.Abort()
			return
		}

		roles, ok := userRoles.([]string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "Invalid user roles format",
			})
			c.Abort()
			return
		}

		// Check if user has any of the required roles
		hasPermission := false
		for _, userRole := range roles {
			for _, requiredRole := range requiredRoles {
				if userRole == requiredRole {
					hasPermission = true
					break
				}
			}
			if hasPermission {
				break
			}
		}

		if !hasPermission {
			c.JSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   "Insufficient permissions",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RateLimitMiddleware implements rate limiting per user/IP
func RateLimitMiddleware() gin.HandlerFunc {
	// TODO: Implement Redis-based rate limiting
	return func(c *gin.Context) {
		// Placeholder implementation
		c.Header("X-RateLimit-Limit", "1000")
		c.Header("X-RateLimit-Remaining", "999")
		c.Header("X-RateLimit-Reset", "3600")
		c.Next()
	}
}

// ProxyMiddleware handles reverse proxy for external services
func ProxyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if this is a proxy request
		proxyTarget := c.GetHeader("X-Proxy-Target")
		if proxyTarget == "" {
			c.Next()
			return
		}

		// TODO: Implement reverse proxy logic
		// This would handle requests to GitLab API, Slack API, etc.
		// through the backend to avoid CORS issues

		c.JSON(http.StatusNotImplemented, gin.H{
			"success": false,
			"error":   "Proxy functionality not yet implemented",
		})
		c.Abort()
	}
}

// RequestLoggingMiddleware logs all API requests
func RequestLoggingMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
			param.ClientIP,
			param.TimeStamp.Format(time.RFC1123),
			param.Method,
			param.Path,
			param.Request.Proto,
			param.StatusCode,
			param.Latency,
			param.Request.UserAgent(),
			param.ErrorMessage,
		)
	})
}

// SecurityHeadersMiddleware adds security headers
func SecurityHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Next()
	}
}

// CORSMiddleware handles Cross-Origin Resource Sharing
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")

		// Allow specific origins (configure based on your frontend URLs)
		allowedOrigins := []string{
			"http://localhost:3000",   // React dev server
			"http://localhost:5173",   // Vite dev server
			"https://your-domain.com", // Production domain
		}

		isAllowed := false
		for _, allowedOrigin := range allowedOrigins {
			if origin == allowedOrigin {
				isAllowed = true
				break
			}
		}

		if isAllowed {
			c.Header("Access-Control-Allow-Origin", origin)
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Requested-With")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Max-Age", "86400")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
