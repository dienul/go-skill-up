package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go-skill-up/internal/dto"
	"go-skill-up/internal/service"

	"github.com/gin-gonic/gin"
)

type mockClassService struct {
	listPublicFn       func(ctx context.Context, page, limit int) ([]dto.ClassResponse, dto.PaginationMeta, error)
	getPublicFn        func(ctx context.Context, classID int64) (*dto.ClassResponse, error)
	createFn           func(ctx context.Context, adminID int64, req dto.CreateClassRequest) (*dto.ClassResponse, error)
	listAdminFn        func(ctx context.Context, adminID int64, page, limit int) ([]dto.ClassResponse, dto.PaginationMeta, error)
	getAdminFn         func(ctx context.Context, adminID, classID int64) (*dto.ClassResponse, error)
	updateFn           func(ctx context.Context, adminID, classID int64, req dto.UpdateClassRequest) (*dto.ClassResponse, error)
	listParticipantsFn func(ctx context.Context, adminID, classID int64, page, limit int) ([]dto.ParticipantResponse, dto.PaginationMeta, error)
}

func (m *mockClassService) ListPublicClasses(ctx context.Context, page, limit int) ([]dto.ClassResponse, dto.PaginationMeta, error) {
	return m.listPublicFn(ctx, page, limit)
}
func (m *mockClassService) GetPublicClassDetail(ctx context.Context, classID int64) (*dto.ClassResponse, error) {
	return m.getPublicFn(ctx, classID)
}
func (m *mockClassService) CreateClass(ctx context.Context, adminID int64, req dto.CreateClassRequest) (*dto.ClassResponse, error) {
	return m.createFn(ctx, adminID, req)
}
func (m *mockClassService) ListAdminClasses(ctx context.Context, adminID int64, page, limit int) ([]dto.ClassResponse, dto.PaginationMeta, error) {
	return m.listAdminFn(ctx, adminID, page, limit)
}
func (m *mockClassService) GetAdminClassDetail(ctx context.Context, adminID, classID int64) (*dto.ClassResponse, error) {
	return m.getAdminFn(ctx, adminID, classID)
}
func (m *mockClassService) UpdateClass(ctx context.Context, adminID, classID int64, req dto.UpdateClassRequest) (*dto.ClassResponse, error) {
	return m.updateFn(ctx, adminID, classID, req)
}
func (m *mockClassService) ListClassParticipants(ctx context.Context, adminID, classID int64, page, limit int) ([]dto.ParticipantResponse, dto.PaginationMeta, error) {
	return m.listParticipantsFn(ctx, adminID, classID, page, limit)
}

func newTestRouter(svc service.ClassService, setAuth gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewClassHandler(svc)

	v1 := r.Group("/api/v1")
	v1.GET("/classes", h.ListPublicClasses)
	v1.GET("/classes/:class_id", h.GetPublicClassDetail)

	admin := v1.Group("/admin")
	if setAuth != nil {
		admin.Use(setAuth)
	}
	admin.POST("/classes", h.CreateClass)
	admin.GET("/classes", h.ListAdminClasses)
	admin.GET("/classes/:class_id", h.GetAdminClassDetail)
	admin.PATCH("/classes/:class_id", h.UpdateClass)
	admin.GET("/classes/:class_id/participants", h.ListClassParticipants)
	return r
}

func asAdmin(id int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(ContextKeyUserID, id)
		c.Set(ContextKeyRole, "admin")
		c.Next()
	}
}

func asStudent(id int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(ContextKeyUserID, id)
		c.Set(ContextKeyRole, "student")
		c.Next()
	}
}

func TestPublicCatalog_NoAuthAndPaginationValidation(t *testing.T) {
	svc := &mockClassService{
		listPublicFn: func(_ context.Context, page, limit int) ([]dto.ClassResponse, dto.PaginationMeta, error) {
			return []dto.ClassResponse{
				{ID: 1, Name: "Go Dasar", Description: "Belajar Go", Category: "Programming", Price: "150000.00", Status: "active"},
			}, dto.NewPaginationMeta(page, limit, 1), nil
		},
	}

	r := newTestRouter(svc, nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/classes", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var body dto.APIResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if !body.Success || body.Meta == nil || body.Meta.Total != 1 {
		t.Fatalf("unexpected body: %+v", body)
	}

	// limit > 100 -> 422
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/classes?limit=101", nil))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for limit=101, got %d", w.Code)
	}

	// Duplikat query param -> 422
	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/classes?page=1&page=2", nil))
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for duplicate page, got %d", w.Code)
	}
}

func TestPublicDetail_SuccessInvalidIDAndNotFound(t *testing.T) {
	svc := &mockClassService{
		getPublicFn: func(_ context.Context, classID int64) (*dto.ClassResponse, error) {
			if classID == 1 {
				return &dto.ClassResponse{ID: 1, Name: "Go Dasar", Price: "150000.00", Status: "active"}, nil
			}
			return nil, service.ErrNotFound
		},
	}
	r := newTestRouter(svc, nil)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/classes/1", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	for _, badID := range []string{"abc", "01", "0", "-5"} {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/classes/"+badID, nil))
		if w.Code != http.StatusUnprocessableEntity {
			t.Fatalf("id %q: expected 422, got %d", badID, w.Code)
		}
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/classes/99", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestCreateClass_SecurityAndValidation(t *testing.T) {
	svc := &mockClassService{
		createFn: func(_ context.Context, adminID int64, req dto.CreateClassRequest) (*dto.ClassResponse, error) {
			if adminID != 1 {
				t.Fatalf("expected adminID from context to be 1, got %d", adminID)
			}
			return &dto.ClassResponse{
				ID: 1, Name: req.Name, Description: req.Description, Category: req.Category, Price: req.Price, Status: req.Status,
			}, nil
		},
	}

	validBody := `{"name":"Go Dasar","description":"Belajar Go","category":"Programming","price":"150000.00","status":"active"}`

	cases := []struct {
		name        string
		auth        gin.HandlerFunc
		contentType string
		body        string
		wantStatus  int
	}{
		{"tanpa auth", nil, "application/json", validBody, http.StatusUnauthorized},
		{"role student", asStudent(5), "application/json", validBody, http.StatusForbidden},
		{"content-type salah", asAdmin(1), "", validBody, http.StatusUnsupportedMediaType},
		{"field asing admin_id", asAdmin(1), "application/json", `{"name":"Go","description":"D","category":"C","price":"150000.00","status":"active","admin_id":99}`, http.StatusUnprocessableEntity},
		{"harga bertipe angka", asAdmin(1), "application/json", `{"name":"Go","description":"D","category":"C","price":150000,"status":"active"}`, http.StatusUnprocessableEntity},
		{"json malformed", asAdmin(1), "application/json", `{broken`, http.StatusBadRequest},
		{"sukses create", asAdmin(1), "application/json", validBody, http.StatusCreated},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/classes", strings.NewReader(tc.body))
			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}
			newTestRouter(svc, tc.auth).ServeHTTP(w, req)
			if w.Code != tc.wantStatus {
				t.Fatalf("expected %d, got %d: %s", tc.wantStatus, w.Code, w.Body.String())
			}
		})
	}
}

func TestAdminListAndDetail(t *testing.T) {
	svc := &mockClassService{
		listAdminFn: func(_ context.Context, adminID int64, page, limit int) ([]dto.ClassResponse, dto.PaginationMeta, error) {
			if adminID != 1 {
				t.Fatalf("expected adminID=1, got %d", adminID)
			}
			return []dto.ClassResponse{
				{ID: 1, Name: "Go Dasar", Price: "150000.00", Status: "inactive"},
			}, dto.NewPaginationMeta(page, limit, 1), nil
		},
		getAdminFn: func(_ context.Context, adminID, classID int64) (*dto.ClassResponse, error) {
			if adminID == 1 && classID == 1 {
				return &dto.ClassResponse{ID: 1, Name: "Go Dasar", Price: "150000.00", Status: "inactive"}, nil
			}
			return nil, service.ErrNotFound
		},
	}

	w := httptest.NewRecorder()
	newTestRouter(svc, asAdmin(1)).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes?page=1&limit=10", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	newTestRouter(svc, asStudent(5)).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}

	w = httptest.NewRecorder()
	newTestRouter(svc, asAdmin(1)).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes/1", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	// Admin lain mendapat 404
	w = httptest.NewRecorder()
	newTestRouter(svc, asAdmin(2)).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes/1", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestUpdateClass_SuccessRejectsNullAndMasksInternalError(t *testing.T) {
	svc := &mockClassService{
		updateFn: func(_ context.Context, adminID, classID int64, req dto.UpdateClassRequest) (*dto.ClassResponse, error) {
			if classID == 500 {
				return nil, errors.New("pq: secret db detail")
			}
			if adminID != 1 {
				return nil, service.ErrNotFound
			}
			status := "active"
			if req.Status != nil {
				status = *req.Status
			}
			return &dto.ClassResponse{ID: classID, Name: "Go Dasar", Price: "175000.00", Status: status}, nil
		},
	}

	r := newTestRouter(svc, asAdmin(1))

	// Sukses partial update -> 200
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/admin/classes/1", strings.NewReader(`{"status":"inactive"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	// Nilai null eksplisit -> 422
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/admin/classes/1", strings.NewReader(`{"price":null}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for null field, got %d", w.Code)
	}

	// Admin lain -> 404
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/admin/classes/1", strings.NewReader(`{"status":"inactive"}`))
	req.Header.Set("Content-Type", "application/json")
	newTestRouter(svc, asAdmin(2)).ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-owner patch, got %d", w.Code)
	}

	// Error internal tidak boleh bocor ke response -> 500
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPatch, "/api/v1/admin/classes/500", strings.NewReader(`{"status":"inactive"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "secret db detail") {
		t.Fatalf("internal error leaked in body: %s", w.Body.String())
	}
}

func TestListClassParticipants_SuccessAndNonOwner(t *testing.T) {
	svc := &mockClassService{
		listParticipantsFn: func(_ context.Context, adminID, classID int64, page, limit int) ([]dto.ParticipantResponse, dto.PaginationMeta, error) {
			if adminID != 1 {
				return nil, dto.PaginationMeta{}, service.ErrNotFound
			}
			return []dto.ParticipantResponse{
				{UserID: 5, Name: "Student Demo", JoinedAt: time.Date(2026, 12, 25, 1, 0, 0, 0, time.UTC)},
			}, dto.NewPaginationMeta(page, limit, 1), nil
		},
	}

	w := httptest.NewRecorder()
	newTestRouter(svc, asAdmin(1)).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes/1/participants", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "password") {
		t.Fatalf("response must not expose password fields: %s", w.Body.String())
	}

	// Non-owner admin -> 404
	w = httptest.NewRecorder()
	newTestRouter(svc, asAdmin(2)).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes/1/participants", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}

	// Student -> 403
	w = httptest.NewRecorder()
	newTestRouter(svc, asStudent(5)).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/classes/1/participants", nil))
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}
