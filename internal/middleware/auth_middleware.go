package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"go-skill-up/internal/utils"

	"github.com/gin-gonic/gin"
)

const (
	UserIDKey = "userID"
	RoleKey   = "role"
)

// Authenticate verifies a Bearer token before a protected handler runs.
func Authenticate(secret string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		parts := strings.Split(ctx.GetHeader("Authorization"), " ")
		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": "UNAUTHORIZED", "message": "Authentication required"},
			})
			return
		}

		claims, err := utils.VerifyToken(parts[1], secret)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": "UNAUTHORIZED", "message": "Authentication required"},
			})
			return
		}
		userID, err := strconv.ParseInt(claims.Subject, 10, 64)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": "UNAUTHORIZED", "message": "Authentication required"},
			})
			return
		}
		ctx.Set(UserIDKey, userID)
		ctx.Set(RoleKey, claims.Role)
		ctx.Next()
	}
}
