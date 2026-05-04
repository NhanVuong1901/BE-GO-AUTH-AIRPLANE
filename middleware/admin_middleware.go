package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		roleAny, exists := c.Get("role")
		if !exists || roleAny != "admin" {
			c.JSON(http.StatusForbidden, gin.H{"message": "admin permission required"})
			c.Abort()
			return
		}

		c.Next()
	}
}
