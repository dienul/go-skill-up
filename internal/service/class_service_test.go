package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"go-skill-up/internal/dto"
	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
)

type mockClassRepo struct {
	createFn           func(ctx context.Context, class *models.Class) error
	findPublicByIDFn   func(ctx context.Context, classID int64) (*models.Class, error)
	listPublicFn       func(ctx context.Context, offset, limit int) ([]models.Class, int64, error)
	findByIDAndAdminFn func(ctx context.Context, classID, adminID int64) (*models.Class, error)
	listByAdminFn      func(ctx context.Context, adminID int64, offset, limit int) ([]models.Class, int64, error)
	updateOwnedFn      func(ctx context.Context, classID, adminID int64, updates map[string]any) (*models.Class, error)
	listParticipantsFn func(ctx context.Context, classID int64, offset, limit int) ([]repository.ParticipantRecord, int64, error)
}

func (m *mockClassRepo) Create(ctx context.Context, class *models.Class) error {
	return m.createFn(ctx, class)
}
func (m *mockClassRepo) FindPublicByID(ctx context.Context, classID int64) (*models.Class, error) {
	return m.findPublicByIDFn(ctx, classID)
}
func (m *mockClassRepo) ListPublic(ctx context.Context, offset, limit int) ([]models.Class, int64, error) {
	return m.listPublicFn(ctx, offset, limit)
}
func (m *mockClassRepo) FindByIDAndAdmin(ctx context.Context, classID, adminID int64) (*models.Class, error) {
	return m.findByIDAndAdminFn(ctx, classID, adminID)
}
func (m *mockClassRepo) ListByAdmin(ctx context.Context, adminID int64, offset, limit int) ([]models.Class, int64, error) {
	return m.listByAdminFn(ctx, adminID, offset, limit)
}
func (m *mockClassRepo) UpdateOwned(ctx context.Context, classID, adminID int64, updates map[string]any) (*models.Class, error) {
	return m.updateOwnedFn(ctx, classID, adminID, updates)
}
func (m *mockClassRepo) ListParticipantsByClass(ctx context.Context, classID int64, offset, limit int) ([]repository.ParticipantRecord, int64, error) {
	return m.listParticipantsFn(ctx, classID, offset, limit)
}

func TestCreateClass_SuccessAndNormalizePrice(t *testing.T) {
	var saved *models.Class
	repo := &mockClassRepo{
		createFn: func(_ context.Context, class *models.Class) error {
			class.ID = 10
			saved = class
			return nil
		},
	}

	svc := NewClassService(repo)
	res, err := svc.CreateClass(context.Background(), 7, dto.CreateClassRequest{
		Name:        "  Go Dasar  ",
		Description: "Belajar Go dari nol",
		Category:    "Programming",
		Price:       "150000",
		Status:      "active",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.AdminID != 7 || saved.Price != "150000.00" || saved.Name != "Go Dasar" {
		t.Fatalf("unexpected saved entity: %+v", saved)
	}
	if res.ID != 10 || res.Price != "150000.00" || res.Status != "active" {
		t.Fatalf("unexpected response: %+v", res)
	}
}

func TestCreateClass_RejectsInvalidInput(t *testing.T) {
	svc := NewClassService(&mockClassRepo{})
	badPrices := []string{"0", "0.00", "-100.00", "100.123", "00100", "1e5", "abc", ""}

	for _, price := range badPrices {
		_, err := svc.CreateClass(context.Background(), 1, dto.CreateClassRequest{
			Name:        "Go Dasar",
			Description: "Belajar Go",
			Category:    "Programming",
			Price:       price,
			Status:      "active",
		})
		var valErr *ValidationError
		if !errors.As(err, &valErr) {
			t.Fatalf("price %q: expected ValidationError, got %v", price, err)
		}
	}

	// Blank text dan status invalid
	_, err := svc.CreateClass(context.Background(), 1, dto.CreateClassRequest{
		Name:        "   ",
		Description: "",
		Category:    "  ",
		Price:       "150000.00",
		Status:      "draft",
	})
	var valErr *ValidationError
	if !errors.As(err, &valErr) || len(valErr.Details) != 4 {
		t.Fatalf("expected 4 validation details, got %v", err)
	}
}

func TestListAndGetPublicClasses(t *testing.T) {
	repo := &mockClassRepo{
		listPublicFn: func(_ context.Context, offset, limit int) ([]models.Class, int64, error) {
			if offset != 0 || limit != 20 {
				t.Fatalf("unexpected pagination offset=%d limit=%d", offset, limit)
			}
			return []models.Class{}, 0, nil
		},
		findPublicByIDFn: func(_ context.Context, classID int64) (*models.Class, error) {
			if classID != 1 {
				return nil, repository.ErrNotFound
			}
			return &models.Class{
				ID: 1, Name: "Go Dasar", Description: "Belajar Go",
				Category: "Programming", Price: "150000.00", Status: "active",
			}, nil
		},
	}

	svc := NewClassService(repo)

	items, meta, err := svc.ListPublicClasses(context.Background(), 1, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if items == nil || len(items) != 0 || meta.Total != 0 || meta.TotalPages != 0 {
		t.Fatalf("unexpected empty list response: items=%#v meta=%+v", items, meta)
	}

	_, _, err = svc.ListPublicClasses(context.Background(), 1, 101)
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for limit > 100, got %v", err)
	}

	detail, err := svc.GetPublicClassDetail(context.Background(), 1)
	if err != nil || detail.ID != 1 || detail.Status != "active" {
		t.Fatalf("unexpected detail: res=%+v err=%v", detail, err)
	}

	_, err = svc.GetPublicClassDetail(context.Background(), 99)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestListAndGetAdminClasses(t *testing.T) {
	repo := &mockClassRepo{
		listByAdminFn: func(_ context.Context, adminID int64, offset, limit int) ([]models.Class, int64, error) {
			if adminID != 1 || offset != 10 || limit != 10 {
				t.Fatalf("unexpected args adminID=%d offset=%d limit=%d", adminID, offset, limit)
			}
			return []models.Class{
				{ID: 11, AdminID: 1, Name: "Go Lanjut", Description: "D", Category: "Programming", Price: "200000.00", Status: "inactive"},
			}, 11, nil
		},
		findByIDAndAdminFn: func(_ context.Context, classID, adminID int64) (*models.Class, error) {
			if classID == 11 && adminID == 1 {
				return &models.Class{ID: 11, AdminID: 1, Name: "Go Lanjut", Status: "inactive"}, nil
			}
			return nil, repository.ErrNotFound
		},
	}

	svc := NewClassService(repo)

	items, meta, err := svc.ListAdminClasses(context.Background(), 1, 2, 10)
	if err != nil || len(items) != 1 || meta.Total != 11 || meta.TotalPages != 2 {
		t.Fatalf("unexpected admin list: items=%+v meta=%+v err=%v", items, meta, err)
	}

	detail, err := svc.GetAdminClassDetail(context.Background(), 1, 11)
	if err != nil || detail.Status != "inactive" {
		t.Fatalf("unexpected admin detail: detail=%+v err=%v", detail, err)
	}

	// Admin lain tidak boleh membaca kelas Admin 1
	_, err = svc.GetAdminClassDetail(context.Background(), 2, 11)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-owner detail, got %v", err)
	}
}

func TestUpdateClass_PartialAndOwnership(t *testing.T) {
	newPrice := "175000.5"
	newStatus := "inactive"
	var captured map[string]any

	repo := &mockClassRepo{
		updateOwnedFn: func(_ context.Context, classID, adminID int64, updates map[string]any) (*models.Class, error) {
			if adminID != 1 {
				return nil, repository.ErrNotFound
			}
			captured = updates
			price, _ := updates["price"].(string)
			status, _ := updates["status"].(string)
			return &models.Class{
				ID:          classID,
				AdminID:     adminID,
				Name:        "Go Dasar",
				Description: "Belajar Go",
				Category:    "Programming",
				Price:       price,
				Status:      status,
			}, nil
		},
	}

	svc := NewClassService(repo)

	res, err := svc.UpdateClass(context.Background(), 1, 5, dto.UpdateClassRequest{
		Price:  &newPrice,
		Status: &newStatus,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Price != "175000.50" || res.Status != "inactive" {
		t.Fatalf("unexpected response: %+v", res)
	}
	if _, hasName := captured["name"]; hasName {
		t.Fatalf("did not expect name in partial update map: %+v", captured)
	}
	if _, hasUpdatedAt := captured["updated_at"]; !hasUpdatedAt {
		t.Fatalf("expected updated_at in update map: %+v", captured)
	}

	// Admin lain mendapat ErrNotFound
	_, err = svc.UpdateClass(context.Background(), 2, 5, dto.UpdateClassRequest{Status: &newStatus})
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-owner update, got %v", err)
	}

	// Payload PATCH kosong ditolak
	_, err = svc.UpdateClass(context.Background(), 1, 5, dto.UpdateClassRequest{})
	var valErr *ValidationError
	if !errors.As(err, &valErr) {
		t.Fatalf("expected ValidationError for empty PATCH, got %v", err)
	}
}

func TestListClassParticipants_OwnershipCheckedBeforeQuery(t *testing.T) {
	participantsCalled := false
	repo := &mockClassRepo{
		findByIDAndAdminFn: func(_ context.Context, classID, adminID int64) (*models.Class, error) {
			if adminID != 1 {
				return nil, repository.ErrNotFound
			}
			return &models.Class{ID: classID, AdminID: adminID}, nil
		},
		listParticipantsFn: func(_ context.Context, classID int64, offset, limit int) ([]repository.ParticipantRecord, int64, error) {
			participantsCalled = true
			if classID == 2 {
				return []repository.ParticipantRecord{}, 0, nil
			}
			return []repository.ParticipantRecord{
				{UserID: 5, Name: "Student Demo", JoinedAt: time.Date(2026, 12, 25, 1, 0, 0, 0, time.UTC)},
			}, 1, nil
		},
	}

	svc := NewClassService(repo)

	_, _, err := svc.ListClassParticipants(context.Background(), 2, 1, 1, 20)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	if participantsCalled {
		t.Fatal("ListParticipantsByClass must not be called for non-owner admin")
	}

	items, meta, err := svc.ListClassParticipants(context.Background(), 1, 1, 1, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 || items[0].UserID != 5 || meta.Total != 1 || meta.TotalPages != 1 {
		t.Fatalf("unexpected participants result: items=%+v meta=%+v", items, meta)
	}

	emptyItems, emptyMeta, err := svc.ListClassParticipants(context.Background(), 1, 2, 1, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if emptyItems == nil || len(emptyItems) != 0 || emptyMeta.Total != 0 || emptyMeta.TotalPages != 0 {
		t.Fatalf("unexpected empty participants: items=%#v meta=%+v", emptyItems, emptyMeta)
	}
}
