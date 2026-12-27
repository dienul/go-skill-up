// Package service implements business logic and validation rules.
package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"go-skill-up/internal/dto"
	"go-skill-up/internal/models"
	"go-skill-up/internal/repository"
)

var (
	ErrNotFound      = errors.New("class not found")
	ErrStateConflict = errors.New("class state conflict")
)

type ValidationError struct {
	Details []dto.ErrorDetail
}

func (e *ValidationError) Error() string {
	return "validation error"
}

const (
	maxLimit          = 100
	maxNameLen        = 255
	maxCategoryLen    = 100
	maxDescriptionLen = 5000
)

var moneyRegex = regexp.MustCompile(`^(0|[1-9][0-9]{0,11})(\.[0-9]{1,2})?$`)

type ClassService interface {
	ListPublicClasses(ctx context.Context, page, limit int) ([]dto.ClassResponse, dto.PaginationMeta, error)
	GetPublicClassDetail(ctx context.Context, classID int64) (*dto.ClassResponse, error)
	CreateClass(ctx context.Context, adminID int64, req dto.CreateClassRequest) (*dto.ClassResponse, error)
	ListAdminClasses(ctx context.Context, adminID int64, page, limit int) ([]dto.ClassResponse, dto.PaginationMeta, error)
	GetAdminClassDetail(ctx context.Context, adminID, classID int64) (*dto.ClassResponse, error)
	UpdateClass(ctx context.Context, adminID, classID int64, req dto.UpdateClassRequest) (*dto.ClassResponse, error)
	ListClassParticipants(ctx context.Context, adminID, classID int64, page, limit int) ([]dto.ParticipantResponse, dto.PaginationMeta, error)
}

type classService struct {
	repo repository.ClassRepository
}

func NewClassService(repo repository.ClassRepository) ClassService {
	return &classService{repo: repo}
}

func (s *classService) ListPublicClasses(ctx context.Context, page, limit int) ([]dto.ClassResponse, dto.PaginationMeta, error) {
	offset, err := validatePagination(page, limit)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	classes, total, err := s.repo.ListPublic(ctx, offset, limit)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}
	return toClassResponses(classes), dto.NewPaginationMeta(page, limit, total), nil
}

func (s *classService) GetPublicClassDetail(ctx context.Context, classID int64) (*dto.ClassResponse, error) {
	if classID <= 0 {
		return nil, singleValidationErr("class_id", "Harus berupa bilangan bulat positif")
	}

	class, err := s.repo.FindPublicByID(ctx, classID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return toClassResponse(class), nil
}

func (s *classService) CreateClass(ctx context.Context, adminID int64, req dto.CreateClassRequest) (*dto.ClassResponse, error) {
	if adminID <= 0 {
		return nil, singleValidationErr("admin_id", "Tidak valid")
	}

	var details []dto.ErrorDetail

	name, ok := validateRequiredText(req.Name, maxNameLen)
	if !ok {
		details = append(details, dto.ErrorDetail{Field: "name", Message: fmt.Sprintf("Wajib diisi dan maksimal %d karakter", maxNameLen)})
	}
	description, ok := validateRequiredText(req.Description, maxDescriptionLen)
	if !ok {
		details = append(details, dto.ErrorDetail{Field: "description", Message: fmt.Sprintf("Wajib diisi dan maksimal %d karakter", maxDescriptionLen)})
	}
	category, ok := validateRequiredText(req.Category, maxCategoryLen)
	if !ok {
		details = append(details, dto.ErrorDetail{Field: "category", Message: fmt.Sprintf("Wajib diisi dan maksimal %d karakter", maxCategoryLen)})
	}
	price, err := normalizePositiveMoney(req.Price)
	if err != nil {
		details = append(details, dto.ErrorDetail{Field: "price", Message: err.Error()})
	}
	if !isValidStatus(req.Status) {
		details = append(details, dto.ErrorDetail{Field: "status", Message: "Harus bernilai active atau inactive"})
	}

	if len(details) > 0 {
		return nil, &ValidationError{Details: details}
	}

	now := time.Now().UTC()
	class := &models.Class{
		AdminID:     adminID,
		Name:        name,
		Description: description,
		Category:    category,
		Price:       price,
		Status:      req.Status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.Create(ctx, class); err != nil {
		return nil, err
	}
	return toClassResponse(class), nil
}

func (s *classService) ListAdminClasses(ctx context.Context, adminID int64, page, limit int) ([]dto.ClassResponse, dto.PaginationMeta, error) {
	if adminID <= 0 {
		return nil, dto.PaginationMeta{}, singleValidationErr("admin_id", "Tidak valid")
	}
	offset, err := validatePagination(page, limit)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	classes, total, err := s.repo.ListByAdmin(ctx, adminID, offset, limit)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}
	return toClassResponses(classes), dto.NewPaginationMeta(page, limit, total), nil
}

func (s *classService) GetAdminClassDetail(ctx context.Context, adminID, classID int64) (*dto.ClassResponse, error) {
	if adminID <= 0 {
		return nil, singleValidationErr("admin_id", "Tidak valid")
	}
	if classID <= 0 {
		return nil, singleValidationErr("class_id", "Harus berupa bilangan bulat positif")
	}

	class, err := s.repo.FindByIDAndAdmin(ctx, classID, adminID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return toClassResponse(class), nil
}

func (s *classService) UpdateClass(ctx context.Context, adminID, classID int64, req dto.UpdateClassRequest) (*dto.ClassResponse, error) {
	if adminID <= 0 {
		return nil, singleValidationErr("admin_id", "Tidak valid")
	}
	if classID <= 0 {
		return nil, singleValidationErr("class_id", "Harus berupa bilangan bulat positif")
	}

	updates := make(map[string]any)
	var details []dto.ErrorDetail

	if req.Name != nil {
		val, ok := validateRequiredText(*req.Name, maxNameLen)
		if !ok {
			details = append(details, dto.ErrorDetail{Field: "name", Message: fmt.Sprintf("Tidak boleh kosong dan maksimal %d karakter", maxNameLen)})
		} else {
			updates["name"] = val
		}
	}
	if req.Description != nil {
		val, ok := validateRequiredText(*req.Description, maxDescriptionLen)
		if !ok {
			details = append(details, dto.ErrorDetail{Field: "description", Message: fmt.Sprintf("Tidak boleh kosong dan maksimal %d karakter", maxDescriptionLen)})
		} else {
			updates["description"] = val
		}
	}
	if req.Category != nil {
		val, ok := validateRequiredText(*req.Category, maxCategoryLen)
		if !ok {
			details = append(details, dto.ErrorDetail{Field: "category", Message: fmt.Sprintf("Tidak boleh kosong dan maksimal %d karakter", maxCategoryLen)})
		} else {
			updates["category"] = val
		}
	}
	if req.Price != nil {
		price, err := normalizePositiveMoney(*req.Price)
		if err != nil {
			details = append(details, dto.ErrorDetail{Field: "price", Message: err.Error()})
		} else {
			updates["price"] = price
		}
	}
	if req.Status != nil {
		if !isValidStatus(*req.Status) {
			details = append(details, dto.ErrorDetail{Field: "status", Message: "Harus bernilai active atau inactive"})
		} else {
			updates["status"] = *req.Status
		}
	}

	if len(details) > 0 {
		return nil, &ValidationError{Details: details}
	}
	if len(updates) == 0 {
		return nil, singleValidationErr("body", "Minimal satu field harus diubah")
	}

	updates["updated_at"] = time.Now().UTC()

	updated, err := s.repo.UpdateOwned(ctx, classID, adminID, updates)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return toClassResponse(updated), nil
}

func (s *classService) ListClassParticipants(ctx context.Context, adminID, classID int64, page, limit int) ([]dto.ParticipantResponse, dto.PaginationMeta, error) {
	if adminID <= 0 {
		return nil, dto.PaginationMeta{}, singleValidationErr("admin_id", "Tidak valid")
	}
	if classID <= 0 {
		return nil, dto.PaginationMeta{}, singleValidationErr("class_id", "Harus berupa bilangan bulat positif")
	}
	offset, err := validatePagination(page, limit)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	if _, err := s.repo.FindByIDAndAdmin(ctx, classID, adminID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, dto.PaginationMeta{}, ErrNotFound
		}
		return nil, dto.PaginationMeta{}, err
	}

	records, total, err := s.repo.ListParticipantsByClass(ctx, classID, offset, limit)
	if err != nil {
		return nil, dto.PaginationMeta{}, err
	}

	items := make([]dto.ParticipantResponse, 0, len(records))
	for _, r := range records {
		items = append(items, dto.ParticipantResponse{
			UserID:   r.UserID,
			Name:     r.Name,
			JoinedAt: r.JoinedAt.UTC(),
		})
	}
	return items, dto.NewPaginationMeta(page, limit, total), nil
}

func validatePagination(page, limit int) (int, error) {
	var details []dto.ErrorDetail
	if page < 1 {
		details = append(details, dto.ErrorDetail{Field: "page", Message: "Harus berupa bilangan bulat positif"})
	}
	if limit < 1 || limit > maxLimit {
		details = append(details, dto.ErrorDetail{Field: "limit", Message: "Harus berupa bilangan bulat 1 sampai 100"})
	}
	if len(details) > 0 {
		return 0, &ValidationError{Details: details}
	}
	if page-1 > math.MaxInt/limit {
		return 0, singleValidationErr("page", "Nilai halaman melebihi batas")
	}
	return (page - 1) * limit, nil
}

func validateRequiredText(raw string, maxLen int) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > maxLen {
		return "", false
	}
	return trimmed, true
}

func normalizePositiveMoney(raw string) (string, error) {
	if !moneyRegex.MatchString(raw) {
		return "", errors.New("harus berupa string desimal positif maksimal 12 digit bulat dan 2 digit desimal")
	}

	parts := strings.Split(raw, ".")
	intPart, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return "", errors.New("format harga tidak valid")
	}

	var fracPart int64
	if len(parts) == 2 {
		fracStr := parts[1]
		if len(fracStr) == 1 {
			fracStr += "0"
		}
		fracPart, err = strconv.ParseInt(fracStr, 10, 64)
		if err != nil {
			return "", errors.New("format harga tidak valid")
		}
	}

	cents := intPart*100 + fracPart
	if cents <= 0 {
		return "", errors.New("harus lebih dari nol")
	}
	return fmt.Sprintf("%d.%02d", cents/100, cents%100), nil
}

func isValidStatus(status string) bool {
	return status == dto.ClassStatusActive || status == dto.ClassStatusInactive
}

func singleValidationErr(field, message string) error {
	return &ValidationError{
		Details: []dto.ErrorDetail{{Field: field, Message: message}},
	}
}

func toClassResponse(c *models.Class) *dto.ClassResponse {
	return &dto.ClassResponse{
		ID:          c.ID,
		Name:        c.Name,
		Description: c.Description,
		Category:    c.Category,
		Price:       c.Price,
		Status:      c.Status,
	}
}

func toClassResponses(classes []models.Class) []dto.ClassResponse {
	items := make([]dto.ClassResponse, 0, len(classes))
	for i := range classes {
		items = append(items, *toClassResponse(&classes[i]))
	}
	return items
}
