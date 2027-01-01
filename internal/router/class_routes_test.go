package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	_ "go-skill-up/docs"
	"go-skill-up/internal/handler"
	"go-skill-up/internal/middleware"
	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/service"
	"go-skill-up/internal/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	classTestSecret   = "class-routes-test-secret"
	classTestPassword = "class-test-password"
)

// memoryUsers replaces PostgreSQL for registration and login.
type memoryUsers struct {
	users []models.User
}

func (store *memoryUsers) FindByEmail(_ context.Context, email string) (*models.User, error) {
	for i := range store.users {
		if store.users[i].Email == email {
			return &store.users[i], nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (store *memoryUsers) Create(_ context.Context, user *models.User) error {
	user.ID = int64(len(store.users) + 1)
	store.users = append(store.users, *user)
	return nil
}

// memoryClasses replaces PostgreSQL and applies the same ownership and status filters.
type memoryClasses struct {
	classes []models.Class
}

func (store *memoryClasses) Create(_ context.Context, class *models.Class) error {
	class.ID = int64(len(store.classes) + 1)
	store.classes = append(store.classes, *class)
	return nil
}

func (store *memoryClasses) FindPublicByID(_ context.Context, classID int64) (*models.Class, error) {
	for i := range store.classes {
		if store.classes[i].ID == classID && store.classes[i].Status == "active" {
			return &store.classes[i], nil
		}
	}
	return nil, repository.ErrNotFound
}

func (store *memoryClasses) ListPublic(_ context.Context, _, _ int) ([]models.Class, int64, error) {
	var found []models.Class
	for _, class := range store.classes {
		if class.Status == "active" {
			found = append(found, class)
		}
	}
	return found, int64(len(found)), nil
}

func (store *memoryClasses) FindByIDAndAdmin(_ context.Context, classID, adminID int64) (*models.Class, error) {
	for i := range store.classes {
		if store.classes[i].ID == classID && store.classes[i].AdminID == adminID {
			return &store.classes[i], nil
		}
	}
	return nil, repository.ErrNotFound
}

func (store *memoryClasses) ListByAdmin(_ context.Context, adminID int64, _, _ int) ([]models.Class, int64, error) {
	var found []models.Class
	for _, class := range store.classes {
		if class.AdminID == adminID {
			found = append(found, class)
		}
	}
	return found, int64(len(found)), nil
}

func (store *memoryClasses) UpdateOwned(ctx context.Context, classID, adminID int64, updates map[string]any) (*models.Class, error) {
	class, err := store.FindByIDAndAdmin(ctx, classID, adminID)
	if err != nil {
		return nil, err
	}
	if price, ok := updates["price"].(string); ok {
		class.Price = price
	}
	return class, nil
}

func (store *memoryClasses) ListParticipantsByClass(_ context.Context, _ int64, _, _ int) ([]repository.ParticipantRecord, int64, error) {
	return []repository.ParticipantRecord{{UserID: 3, Name: "Student", JoinedAt: time.Now()}}, 1, nil
}

// newClassTestEngine wires the routes as main.go does, with in-memory stores.
// Users 1 and 2 are Admins and user 3 is a Student. Class 1 (active) and class 2
// (inactive) belong to Admin 1.
func newClassTestEngine(t *testing.T) *gin.Engine {
	t.Helper()
	hash, err := utils.HashPassword(classTestPassword)
	if err != nil {
		t.Fatal(err)
	}
	users := &memoryUsers{users: []models.User{
		{ID: 1, Name: "Admin One", Email: "admin1@example.com", PasswordHash: hash, Role: "admin"},
		{ID: 2, Name: "Admin Two", Email: "admin2@example.com", PasswordHash: hash, Role: "admin"},
		{ID: 3, Name: "Student", Email: "student@example.com", PasswordHash: hash, Role: "student"},
	}}
	classes := &memoryClasses{classes: []models.Class{
		{ID: 1, AdminID: 1, Name: "Active", Description: "D", Category: "C", Price: "150000.00", Status: "active"},
		{ID: 2, AdminID: 1, Name: "Hidden", Description: "D", Category: "C", Price: "150000.00", Status: "inactive"},
	}}

	engine, err := New(handler.NewAuthHandler(service.NewAuthService(users, classTestSecret, time.Hour)))
	if err != nil {
		t.Fatal(err)
	}
	classHandler := handler.NewClassHandler(service.NewClassService(classes))
	if err := RegisterClassRoutes(engine, classHandler, middleware.Authenticate(classTestSecret), middleware.Authorize("admin")); err != nil {
		t.Fatal(err)
	}
	return engine
}

func sendClassRequest(engine http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)
	return response
}

func loginForClassTest(t *testing.T, engine http.Handler, email string) string {
	t.Helper()
	response := sendClassRequest(engine, http.MethodPost, "/api/v1/auth/login", "",
		`{"email":"`+email+`","password":"`+classTestPassword+`"}`)
	var body struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || response.Code != http.StatusOK || body.AccessToken == "" {
		t.Fatalf("login failed for %s with status %d", email, response.Code)
	}
	return body.AccessToken
}

func TestClassRoutesWithRealAuthentication(t *testing.T) {
	const createBody = `{"name":"Go","description":"Learn Go","category":"Programming","price":"100000","status":"active"}`
	const patchBody = `{"price":"175000.00"}`

	adminRoutes := []struct {
		name             string
		method           string
		path             string
		body             string
		ownerStatus      int
		otherAdminStatus int
	}{
		{"create", http.MethodPost, "/api/v1/admin/classes", createBody, http.StatusCreated, http.StatusCreated},
		{"list", http.MethodGet, "/api/v1/admin/classes", "", http.StatusOK, http.StatusOK},
		{"detail", http.MethodGet, "/api/v1/admin/classes/1", "", http.StatusOK, http.StatusNotFound},
		{"update", http.MethodPatch, "/api/v1/admin/classes/1", patchBody, http.StatusOK, http.StatusNotFound},
		{"participants", http.MethodGet, "/api/v1/admin/classes/1/participants", "", http.StatusOK, http.StatusNotFound},
	}

	for _, route := range adminRoutes {
		t.Run(route.name, func(t *testing.T) {
			engine := newClassTestEngine(t)
			callers := []struct {
				name   string
				token  string
				status int
			}{
				{"no token", "", http.StatusUnauthorized},
				{"invalid token", "not-a-jwt", http.StatusUnauthorized},
				{"Student", loginForClassTest(t, engine, "student@example.com"), http.StatusForbidden},
				{"other Admin", loginForClassTest(t, engine, "admin2@example.com"), route.otherAdminStatus},
				{"owner", loginForClassTest(t, engine, "admin1@example.com"), route.ownerStatus},
			}
			for _, caller := range callers {
				response := sendClassRequest(engine, route.method, route.path, caller.token, route.body)
				if response.Code != caller.status {
					t.Errorf("%s: expected %d, got %d: %s", caller.name, caller.status, response.Code, response.Body.String())
				}
			}
		})
	}

	t.Run("list returns only the Admin's own classes", func(t *testing.T) {
		engine := newClassTestEngine(t)
		for email, total := range map[string]int64{"admin1@example.com": 2, "admin2@example.com": 0} {
			response := sendClassRequest(engine, http.MethodGet, "/api/v1/admin/classes", loginForClassTest(t, engine, email), "")
			var body struct {
				Meta struct{ Total int64 }
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil || body.Meta.Total != total {
				t.Errorf("%s: expected %d classes, got %s", email, total, response.Body.String())
			}
		}
	})
}

func TestPublicRoutesWithoutToken(t *testing.T) {
	engine := newClassTestEngine(t)
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{"health", http.MethodGet, "/health", "", http.StatusOK},
		{"register", http.MethodPost, "/api/v1/auth/register", `{"name":"New","email":"new@example.com","password":"new-password"}`, http.StatusCreated},
		{"catalog", http.MethodGet, "/api/v1/classes", "", http.StatusOK},
		{"active class", http.MethodGet, "/api/v1/classes/1", "", http.StatusOK},
		{"inactive class", http.MethodGet, "/api/v1/classes/2", "", http.StatusNotFound},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := sendClassRequest(engine, test.method, test.path, "", test.body)
			if response.Code != test.status {
				t.Fatalf("expected %d, got %d: %s", test.status, response.Code, response.Body.String())
			}
			if strings.Contains(response.Body.String(), "Hidden") {
				t.Error("an inactive class appeared in a public response")
			}
		})
	}
}

func TestSwaggerDocumentsAuthAndClassRoutes(t *testing.T) {
	engine := newClassTestEngine(t)
	EnableSwagger(engine)
	response := sendClassRequest(engine, http.MethodGet, "/swagger/doc.json", "", "")

	var document struct {
		BasePath string
		Paths    map[string]map[string]struct {
			Security []map[string][]string
		}
	}
	if err := json.Unmarshal(response.Body.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	if document.BasePath != "/" {
		t.Errorf("expected base path /, got %q", document.BasePath)
	}

	tests := []struct {
		method    string
		path      string
		protected bool
	}{
		{"get", "/health", false},
		{"post", "/api/v1/auth/register", false},
		{"post", "/api/v1/auth/login", false},
		{"get", "/api/v1/classes", false},
		{"get", "/api/v1/classes/{class_id}", false},
		{"post", "/api/v1/admin/classes", true},
		{"get", "/api/v1/admin/classes", true},
		{"get", "/api/v1/admin/classes/{class_id}", true},
		{"patch", "/api/v1/admin/classes/{class_id}", true},
		{"get", "/api/v1/admin/classes/{class_id}/participants", true},
	}
	for _, test := range tests {
		operation, found := document.Paths[test.path][test.method]
		if !found {
			t.Errorf("missing %s %s", test.method, test.path)
			continue
		}
		if (len(operation.Security) > 0) != test.protected {
			t.Errorf("%s %s: wrong security requirement", test.method, test.path)
		}
	}
}
