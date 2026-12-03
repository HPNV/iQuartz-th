package routing

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"

	"stockflow/backend/constant"
)

func APIKeyAuth(expected string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if expected == "" {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": gin.H{
				"code":    constant.CodeInternal,
				"message": "server is missing API_KEY configuration",
			}})
			return
		}

		provided := c.GetHeader("X-API-Key")
		if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{
				"code":    constant.CodeUnauthorized,
				"message": "missing or invalid X-API-Key header",
			}})
			return
		}

		c.Next()
	}
}
