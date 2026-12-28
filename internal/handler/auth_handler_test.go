package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/service"
	"go-skill-up/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type fakeUsers struct {
	failure    error
	loginUser  *models.User
	loginError error
}

func (fake fakeUsers) Create(_ context.Context, user *models.User) error {
	if fake.failure != nil {
		return fake.failure
	}
	user.ID = 9
	return nil
}

func TestRegisterHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, test := range []struct {
		name, body string
		failure    error
		status     int
		code       string
	}{
		{"success", `{"name":"Student","email":"STUDENT@EXAMPLE.COM","password":"pass"}`, nil, 201, ""},
		{"invalid", `{"name":"","email":"bad","password":""}`, nil, 422, "VALIDATION_ERROR"},
		{"role", `{"name":"Student","email":"student@example.com","password":"pass","role":"admin"}`, nil, 422, "VALIDATION_ERROR"},
		{"role_null", `{"name":"Student","email":"student@example.com","password":"pass","role":null}`, nil, 422, "VALIDATION_ERROR"},
		{"duplicate", `{"name":"Student","email":"student@example.com","password":"pass"}`, repository.ErrEmailExists, 409, "EMAIL_EXISTS"},
		{"failure", `{"name":"Student","email":"student@example.com","password":"pass"}`, errors.New("database secret"), 500, "INTERNAL_ERROR"},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := gin.New()
			engine.POST("/api/v1/auth/register", NewAuthHandler(service.NewAuthService(fakeUsers{failure: test.failure}, "test-secret", time.Hour)).Register)
			request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, request)
			if recorder.Code != test.status {
				t.Fatalf("status %d", recorder.Code)
			}
			body := recorder.Body.Bytes()
			if bytes.Contains(body, []byte("pass")) || bytes.Contains(body, []byte("database secret")) {
				t.Fatal("sensitive response")
			}
			if test.code != "" && !bytes.Contains(body, []byte(test.code)) {
				t.Fatal("wrong error code")
			}
			if test.status == 201 {
				var data struct {
					ID    int64
					Email string
					Role  string
				}
				if err := json.Unmarshal(body, &data); err != nil || data.ID != 9 || data.Email != "student@example.com" || data.Role != "student" {
					t.Fatal("wrong response")
				}
			}
		})
	}
}

func (fake fakeUsers) FindByEmail(_ context.Context, _ string) (*models.User, error) {
	if fake.loginError != nil {
		return nil, fake.loginError
	}
	if fake.loginUser != nil {
		return fake.loginUser, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func TestLoginHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hash, err := utils.HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		body   string
		users  fakeUsers
		status int
		code   string
	}{
		{"student", `{"email":"student@example.com","password":"secret"}`, fakeUsers{loginUser: &models.User{ID: 4, Role: "student", PasswordHash: hash}}, 200, ""},
		{"admin", `{"email":"admin@example.com","password":"secret"}`, fakeUsers{loginUser: &models.User{ID: 5, Role: "admin", PasswordHash: hash}}, 200, ""},
		{"unknown", `{"email":"unknown@example.com","password":"secret"}`, fakeUsers{}, 401, "INVALID_CREDENTIALS"},
		{"wrong password", `{"email":"student@example.com","password":"wrong"}`, fakeUsers{loginUser: &models.User{ID: 4, Role: "student", PasswordHash: hash}}, 401, "INVALID_CREDENTIALS"},
		{"invalid", `{"email":"bad","password":"secret"}`, fakeUsers{}, 422, "VALIDATION_ERROR"},
		{"repository", `{"email":"student@example.com","password":"secret"}`, fakeUsers{loginError: errors.New("database secret")}, 500, "INTERNAL_ERROR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine := gin.New()
			engine.POST("/api/v1/auth/login", NewAuthHandler(service.NewAuthService(tc.users, "test-secret", time.Hour)).Login)
			request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, request)
			if recorder.Code != tc.status {
				t.Fatalf("status %d", recorder.Code)
			}
			if bytes.Contains(recorder.Body.Bytes(), []byte("database secret")) || bytes.Contains(recorder.Body.Bytes(), []byte(hash)) {
				t.Fatal("sensitive response")
			}
			if tc.code != "" && !bytes.Contains(recorder.Body.Bytes(), []byte(tc.code)) {
				t.Fatal("wrong error code")
			}
			if tc.status == 200 {
				var result struct {
					AccessToken string `json:"access_token"`
					TokenType   string `json:"token_type"`
					Role        string `json:"role"`
				}
				if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil || result.AccessToken == "" || result.TokenType != "Bearer" || result.Role != tc.users.loginUser.Role {
					t.Fatal("invalid login response")
				}
			}
		})
	}
}

func TestAuthRequestsRejectUnknownFields(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, test := range []struct{ path, body string }{
		{"/api/v1/auth/register", `{"name":"Student","email":"student@example.com","password":"secret","unknown":1}`},
		{"/api/v1/auth/login", `{"email":"student@example.com","password":"secret","unknown":1}`},
	} {
		engine := gin.New()
		authHandler := NewAuthHandler(service.NewAuthService(fakeUsers{}, "test-secret", time.Hour))
		engine.POST("/api/v1/auth/register", authHandler.Register)
		engine.POST("/api/v1/auth/login", authHandler.Login)
		request := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		engine.ServeHTTP(response, request)
		if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), "VALIDATION_ERROR") {
			t.Fatal("unknown field was accepted")
		}
	}
}
