package permission

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/zhengjianqiao/lab-x/internal/store"
)

// TeamKey is the gin.Context key for the team name.
const TeamKey = "team"

// APIKeyChecker returns a Gin middleware that validates the API key
// and injects the team name into the context.
func APIKeyChecker(s *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := extractAPIKey(c)
		if key == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "API key required"})
			return
		}

		hash := sha256.Sum256([]byte(key))
		keyHash := hex.EncodeToString(hash[:])

		team, err := s.GetAPIKeyTeam(c.Request.Context(), keyHash)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
			return
		}

		c.Set(TeamKey, team)
		c.Next()
	}
}

// GetTeam extracts the team name from the gin context.
func GetTeam(c *gin.Context) string {
	team, _ := c.Get(TeamKey)
	if t, ok := team.(string); ok {
		return t
	}
	return "default"
}

func extractAPIKey(c *gin.Context) string {
	// Header first
	if key := c.GetHeader("X-API-Key"); key != "" {
		return key
	}
	// Query param fallback
	if key := c.Query("api_key"); key != "" {
		return key
	}
	// Bearer token
	auth := c.GetHeader("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}
	return ""
}
