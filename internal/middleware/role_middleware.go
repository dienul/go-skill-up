package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Authorize allows only authenticated users with one of the listed roles.
func Authorize(allowedRoles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID, hasUserID := ctx.Get(UserIDKey)
		role, hasRole := ctx.Get(RoleKey)
		id, validID := userID.(int64)
		userRole, validRole := role.(string)
		if !hasUserID || !validID || id <= 0 || !hasRole || !validRole ||
			(userRole != "admin" && userRole != "student") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": "UNAUTHORIZED", "message": "Authentication required"},
			})
			return
		}

		for _, allowed := range allowedRoles {
			if allowed == userRole {
				ctx.Next()
				return
			}
		}

		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"success": false,
			"error":   gin.H{"code": "FORBIDDEN", "message": "Access denied"},
		})
	}
}
