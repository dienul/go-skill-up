package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-skill-up/internal/utils"

	"github.com/gin-gonic/gin"
)

func TestAuthorize(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, test := range []struct {
		name   string
		userID any
		role   any
		roles  []string
		status int
	}{
		{"admin allowed", int64(7), "admin", []string{"admin"}, 200},
		{"student allowed", int64(8), "student", []string{"student"}, 200},
		{"multiple roles", int64(8), "student", []string{"admin", "student"}, 200},
		{"role mismatch", int64(8), "student", []string{"admin"}, 403},
		{"empty allowed roles", int64(7), "admin", nil, 403},
		{"missing context", nil, nil, []string{"admin"}, 401},
		{"invalid user ID", "7", "admin", []string{"admin"}, 401},
		{"zero user ID", int64(0), "admin", []string{"admin"}, 401},
		{"invalid role", int64(7), "other", []string{"other"}, 401},
		{"wrong role type", int64(7), 1, []string{"admin"}, 401},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := gin.New()
			called := false
			engine.GET("/protected", func(ctx *gin.Context) {
				if test.userID != nil {
					ctx.Set(UserIDKey, test.userID)
				}
				if test.role != nil {
					ctx.Set(RoleKey, test.role)
				}
				ctx.Next()
			}, Authorize(test.roles...), func(ctx *gin.Context) { called = true; ctx.Status(200) })
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/protected", nil))
			if response.Code != test.status || called != (test.status == 200) {
				t.Fatal("wrong authorization result")
			}
		})
	}
}

func TestAuthenticateAndAuthorize(t *testing.T) {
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
	for _, test := range []struct {
		name, token string
		status      int
	}{
		{"admin", "Bearer " + admin, 200},
		{"student", "Bearer " + student, 403},
		{"missing", "", 401},
		{"invalid", "Bearer invalid", 401},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := gin.New()
			called := false
			engine.GET("/admin", Authenticate(secret), Authorize("admin"), func(ctx *gin.Context) { called = true; ctx.Status(200) })
			request := httptest.NewRequest(http.MethodGet, "/admin", nil)
			if test.token != "" {
				request.Header.Set("Authorization", test.token)
			}
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, request)
			if response.Code != test.status || called != (test.status == 200) {
				t.Fatal("wrong combined middleware result")
			}
		})
	}
}
