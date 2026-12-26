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

	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/service"

	"github.com/gin-gonic/gin"
)

type fakeUsers struct{ failure error }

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
			engine.POST("/api/v1/auth/register", NewAuthHandler(service.NewAuthService(fakeUsers{test.failure})).Register)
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
