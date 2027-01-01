package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go-skill-up/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestAuthenticate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret"
	admin, err := utils.GenerateToken(7, "admin", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	student, err := utils.GenerateToken(8, "student", secret, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	expired, err := jwt.NewWithClaims(jwt.SigningMethodHS256, utils.TokenClaims{
		Role: "student", RegisteredClaims: jwt.RegisteredClaims{
			Subject: "8", IssuedAt: jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
		},
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, header string
		status       int
		userID       int64
		role         string
	}{
		{"admin", "Bearer " + admin, 200, 7, "admin"},
		{"student", "Bearer " + student, 200, 8, "student"},
		{"missing", "", 401, 0, ""},
		{"wrong scheme", "Basic " + admin, 401, 0, ""},
		{"empty token", "Bearer ", 401, 0, ""},
		{"extra space", "Bearer  " + admin, 401, 0, ""},
		{"expired", "Bearer " + expired, 401, 0, ""},
		{"bad signature", "Bearer " + student + "x", 401, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := gin.New()
			called := false
			engine.GET("/protected", Authenticate(secret), func(ctx *gin.Context) {
				called = true
				id, exists := ctx.Get(UserIDKey)
				if !exists || id != tc.userID || ctx.GetString(RoleKey) != tc.role {
					t.Error("wrong context values")
				}
				ctx.Status(http.StatusOK)
			})
			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.header != "" {
				request.Header.Set("Authorization", tc.header)
			}
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			if response.Code != tc.status || called != (tc.status == 200) {
				t.Fatal("unexpected middleware result")
			}
			if tc.status == 401 && (!strings.Contains(response.Body.String(), "UNAUTHORIZED") || strings.Contains(response.Body.String(), secret)) {
				t.Fatal("unsafe error response")
			}
		})
	}
}
