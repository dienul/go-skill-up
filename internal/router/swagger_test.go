package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	_ "go-skill-up/docs"
)

func TestSwaggerRoute(t *testing.T) {
	engine, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if status := swaggerStatus(engine, "/swagger/index.html"); status != http.StatusNotFound {
		t.Fatal("Swagger must be disabled by default")
	}

	EnableSwagger(engine)
	if status := swaggerStatus(engine, "/swagger/index.html"); status != http.StatusOK {
		t.Fatal("Swagger UI is unavailable when enabled")
	}
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil))
	if response.Code != http.StatusOK {
		t.Fatal("Swagger document is unavailable")
	}
	var document struct {
		Paths               map[string]any `json:"paths"`
		SecurityDefinitions map[string]any `json:"securityDefinitions"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &document); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/health", "/api/v1/auth/register", "/api/v1/auth/login"} {
		if _, found := document.Paths[path]; !found {
			t.Fatalf("missing documented path %s", path)
		}
	}
	if _, found := document.SecurityDefinitions["BearerAuth"]; !found {
		t.Fatal("Bearer security scheme missing")
	}
}

func swaggerStatus(engine http.Handler, path string) int {
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	return response.Code
}
