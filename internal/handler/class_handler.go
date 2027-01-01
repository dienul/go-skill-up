// Package handler provides HTTP handlers for the API.
package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"go-skill-up/internal/dto"
	"go-skill-up/internal/middleware"
	"go-skill-up/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	// Use the keys set by the authentication middleware.
	ContextKeyUserID = middleware.UserIDKey
	ContextKeyRole   = middleware.RoleKey

	defaultPage         = 1
	defaultLimit        = 20
	maxLimit            = 100
	maxRequestBodyBytes = 1 << 20 // 1 MiB
)

var allowedClassFields = map[string]struct{}{
	"name":        {},
	"description": {},
	"category":    {},
	"price":       {},
	"status":      {},
}

type ClassHandler struct {
	service service.ClassService
}

func NewClassHandler(svc service.ClassService) *ClassHandler {
	return &ClassHandler{service: svc}
}

// ListPublicClasses godoc
// @Summary      Daftar katalog kelas publik
// @Description  Mengembalikan daftar kelas berstatus active dengan pagination tanpa memerlukan login.
// @Tags         Classes (Public)
// @Produce      json
// @Param        page   query     int  false  "Nomor halaman (default 1)"
// @Param        limit  query     int  false  "Jumlah item per halaman (default 20, max 100)"
// @Success      200    {object}  dto.APIResponse{data=[]dto.ClassResponse,meta=dto.PaginationMeta}
// @Failure      422    {object}  dto.APIErrorResponse
// @Failure      500    {object}  dto.APIErrorResponse
// @Router       /api/v1/classes [get]
func (h *ClassHandler) ListPublicClasses(c *gin.Context) {
	page, limit, details := parsePagination(c)
	if len(details) > 0 {
		dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", details...)
		return
	}

	items, meta, err := h.service.ListPublicClasses(c.Request.Context(), page, limit)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	dto.SuccessList(c, items, meta)
}

// GetPublicClassDetail godoc
// @Summary      Detail kelas publik
// @Description  Mengembalikan detail satu kelas berstatus active tanpa peserta, transaksi, atau soal.
// @Tags         Classes (Public)
// @Produce      json
// @Param        class_id  path      int  true  "ID kelas"
// @Success      200       {object}  dto.APIResponse{data=dto.ClassResponse}
// @Failure      404       {object}  dto.APIErrorResponse
// @Failure      422       {object}  dto.APIErrorResponse
// @Failure      500       {object}  dto.APIErrorResponse
// @Router       /api/v1/classes/{class_id} [get]
func (h *ClassHandler) GetPublicClassDetail(c *gin.Context) {
	classID, ok := parsePositiveID(c.Param("class_id"))
	if !ok {
		dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", dto.ErrorDetail{
			Field:   "class_id",
			Message: "Harus berupa bilangan bulat positif",
		})
		return
	}

	class, err := h.service.GetPublicClassDetail(c.Request.Context(), classID)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	dto.Success(c, http.StatusOK, class)
}

// CreateClass godoc
// @Summary      Buat kelas baru (Admin)
// @Description  Membuat kelas baru milik Admin yang sedang login. admin_id diambil dari token JWT.
// @Tags         Classes (Admin)
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        payload  body      dto.CreateClassRequest  true  "Data kelas"
// @Success      201      {object}  dto.APIResponse{data=dto.ClassResponse}
// @Failure      400      {object}  dto.APIErrorResponse
// @Failure      401      {object}  dto.APIErrorResponse
// @Failure      403      {object}  dto.APIErrorResponse
// @Failure      415      {object}  dto.APIErrorResponse
// @Failure      422      {object}  dto.APIErrorResponse
// @Failure      500      {object}  dto.APIErrorResponse
// @Router       /api/v1/admin/classes [post]
func (h *ClassHandler) CreateClass(c *gin.Context) {
	adminID, ok := extractAdminID(c)
	if !ok {
		return
	}

	var req dto.CreateClassRequest
	if !decodeStrictJSON(c, allowedClassFields, &req) {
		return
	}

	created, err := h.service.CreateClass(c.Request.Context(), adminID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	dto.Success(c, http.StatusCreated, created)
}

// ListAdminClasses godoc
// @Summary      Daftar kelas milik Admin
// @Description  Mengembalikan seluruh kelas (active dan inactive) milik Admin yang login.
// @Tags         Classes (Admin)
// @Produce      json
// @Security     BearerAuth
// @Param        page   query     int  false  "Nomor halaman (default 1)"
// @Param        limit  query     int  false  "Jumlah item per halaman (default 20, max 100)"
// @Success      200    {object}  dto.APIResponse{data=[]dto.ClassResponse,meta=dto.PaginationMeta}
// @Failure      401    {object}  dto.APIErrorResponse
// @Failure      403    {object}  dto.APIErrorResponse
// @Failure      422    {object}  dto.APIErrorResponse
// @Failure      500    {object}  dto.APIErrorResponse
// @Router       /api/v1/admin/classes [get]
func (h *ClassHandler) ListAdminClasses(c *gin.Context) {
	adminID, ok := extractAdminID(c)
	if !ok {
		return
	}

	page, limit, details := parsePagination(c)
	if len(details) > 0 {
		dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", details...)
		return
	}

	items, meta, err := h.service.ListAdminClasses(c.Request.Context(), adminID, page, limit)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	dto.SuccessList(c, items, meta)
}

// GetAdminClassDetail godoc
// @Summary      Detail kelas milik Admin
// @Description  Mengembalikan detail kelas milik Admin (active atau inactive).
// @Tags         Classes (Admin)
// @Produce      json
// @Security     BearerAuth
// @Param        class_id  path      int  true  "ID kelas"
// @Success      200       {object}  dto.APIResponse{data=dto.ClassResponse}
// @Failure      401       {object}  dto.APIErrorResponse
// @Failure      403       {object}  dto.APIErrorResponse
// @Failure      404       {object}  dto.APIErrorResponse
// @Failure      422       {object}  dto.APIErrorResponse
// @Failure      500       {object}  dto.APIErrorResponse
// @Router       /api/v1/admin/classes/{class_id} [get]
func (h *ClassHandler) GetAdminClassDetail(c *gin.Context) {
	adminID, ok := extractAdminID(c)
	if !ok {
		return
	}

	classID, ok := parsePositiveID(c.Param("class_id"))
	if !ok {
		dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", dto.ErrorDetail{
			Field:   "class_id",
			Message: "Harus berupa bilangan bulat positif",
		})
		return
	}

	class, err := h.service.GetAdminClassDetail(c.Request.Context(), adminID, classID)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	dto.Success(c, http.StatusOK, class)
}

// UpdateClass godoc
// @Summary      Ubah kelas milik Admin
// @Description  Partial update kelas milik Admin. Minimal satu field wajib dikirim. Tidak mengubah snapshot transaksi.
// @Tags         Classes (Admin)
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        class_id  path      int                     true  "ID kelas"
// @Param        payload   body      dto.UpdateClassRequest  true  "Field kelas yang diubah"
// @Success      200       {object}  dto.APIResponse{data=dto.ClassResponse}
// @Failure      400       {object}  dto.APIErrorResponse
// @Failure      401       {object}  dto.APIErrorResponse
// @Failure      403       {object}  dto.APIErrorResponse
// @Failure      404       {object}  dto.APIErrorResponse
// @Failure      409       {object}  dto.APIErrorResponse
// @Failure      415       {object}  dto.APIErrorResponse
// @Failure      422       {object}  dto.APIErrorResponse
// @Failure      500       {object}  dto.APIErrorResponse
// @Router       /api/v1/admin/classes/{class_id} [patch]
func (h *ClassHandler) UpdateClass(c *gin.Context) {
	adminID, ok := extractAdminID(c)
	if !ok {
		return
	}

	classID, ok := parsePositiveID(c.Param("class_id"))
	if !ok {
		dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", dto.ErrorDetail{
			Field:   "class_id",
			Message: "Harus berupa bilangan bulat positif",
		})
		return
	}

	var req dto.UpdateClassRequest
	if !decodeStrictJSON(c, allowedClassFields, &req) {
		return
	}

	updated, err := h.service.UpdateClass(c.Request.Context(), adminID, classID, req)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	dto.Success(c, http.StatusOK, updated)
}

// ListClassParticipants godoc
// @Summary      Daftar peserta kelas milik Admin
// @Description  Mengembalikan daftar peserta terdaftar pada kelas milik Admin tanpa data password.
// @Tags         Classes (Admin)
// @Produce      json
// @Security     BearerAuth
// @Param        class_id  path      int  true   "ID kelas"
// @Param        page      query     int  false  "Nomor halaman (default 1)"
// @Param        limit     query     int  false  "Jumlah item per halaman (default 20, max 100)"
// @Success      200       {object}  dto.APIResponse{data=[]dto.ParticipantResponse,meta=dto.PaginationMeta}
// @Failure      401       {object}  dto.APIErrorResponse
// @Failure      403       {object}  dto.APIErrorResponse
// @Failure      404       {object}  dto.APIErrorResponse
// @Failure      422       {object}  dto.APIErrorResponse
// @Failure      500       {object}  dto.APIErrorResponse
// @Router       /api/v1/admin/classes/{class_id}/participants [get]
func (h *ClassHandler) ListClassParticipants(c *gin.Context) {
	adminID, ok := extractAdminID(c)
	if !ok {
		return
	}

	classID, ok := parsePositiveID(c.Param("class_id"))
	if !ok {
		dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", dto.ErrorDetail{
			Field:   "class_id",
			Message: "Harus berupa bilangan bulat positif",
		})
		return
	}

	page, limit, details := parsePagination(c)
	if len(details) > 0 {
		dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", details...)
		return
	}

	items, meta, err := h.service.ListClassParticipants(c.Request.Context(), adminID, classID, page, limit)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	dto.SuccessList(c, items, meta)
}

func extractAdminID(c *gin.Context) (int64, bool) {
	rawRole, roleExists := c.Get(ContextKeyRole)
	rawUserID, userExists := c.Get(ContextKeyUserID)
	if !roleExists || !userExists {
		dto.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Token tidak valid atau tidak ditemukan")
		return 0, false
	}

	role, ok := rawRole.(string)
	if !ok {
		dto.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Token tidak valid atau tidak ditemukan")
		return 0, false
	}
	if role != "admin" {
		dto.Error(c, http.StatusForbidden, "FORBIDDEN", "Akses hanya untuk admin")
		return 0, false
	}

	userID, ok := rawUserID.(int64)
	if !ok || userID <= 0 {
		dto.Error(c, http.StatusUnauthorized, "UNAUTHORIZED", "Token tidak valid atau tidak ditemukan")
		return 0, false
	}
	return userID, true
}

func decodeStrictJSON(c *gin.Context, allowed map[string]struct{}, dst any) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		dto.Error(c, http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE", "Content-Type harus application/json")
		return false
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodyBytes)
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			dto.Error(c, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Ukuran request melebihi batas")
			return false
		}
		dto.Error(c, http.StatusBadRequest, "INVALID_JSON", "Body request tidak dapat dibaca")
		return false
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	var rawMap map[string]json.RawMessage
	if err := dec.Decode(&rawMap); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", dto.ErrorDetail{
				Field:   "body",
				Message: "Harus berupa objek JSON",
			})
			return false
		}
		dto.Error(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return false
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		dto.Error(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return false
	}
	if rawMap == nil {
		dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", dto.ErrorDetail{
			Field:   "body",
			Message: "Harus berupa objek JSON",
		})
		return false
	}

	var details []dto.ErrorDetail
	for key, val := range rawMap {
		if _, ok := allowed[key]; !ok {
			details = append(details, dto.ErrorDetail{Field: key, Message: "Field tidak diizinkan"})
			continue
		}
		if bytes.Equal(bytes.TrimSpace(val), []byte("null")) {
			details = append(details, dto.ErrorDetail{Field: key, Message: "Tidak boleh null"})
		}
	}
	if len(details) > 0 {
		dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", details...)
		return false
	}

	decTyped := json.NewDecoder(bytes.NewReader(raw))
	decTyped.DisallowUnknownFields()
	if err := decTyped.Decode(dst); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) {
			dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", dto.ErrorDetail{
				Field:   typeErr.Field,
				Message: "Tipe data tidak valid",
			})
			return false
		}
		dto.Error(c, http.StatusBadRequest, "INVALID_JSON", "Format JSON tidak valid")
		return false
	}
	return true
}

func parsePositiveID(raw string) (int64, bool) {
	if raw == "" || strings.HasPrefix(raw, "+") || strings.HasPrefix(raw, "0") {
		return 0, false
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func parsePagination(c *gin.Context) (int, int, []dto.ErrorDetail) {
	page, limit := defaultPage, defaultLimit
	var details []dto.ErrorDetail
	query := c.Request.URL.Query()

	if values, exists := query["page"]; exists {
		if len(values) != 1 || values[0] == "" {
			details = append(details, dto.ErrorDetail{Field: "page", Message: "Harus berupa bilangan bulat positif"})
		} else {
			v, err := parsePositiveInt(values[0])
			if err != nil {
				details = append(details, dto.ErrorDetail{Field: "page", Message: "Harus berupa bilangan bulat positif"})
			} else {
				page = v
			}
		}
	}

	if values, exists := query["limit"]; exists {
		if len(values) != 1 || values[0] == "" {
			details = append(details, dto.ErrorDetail{Field: "limit", Message: "Harus berupa bilangan bulat 1 sampai 100"})
		} else {
			v, err := parsePositiveInt(values[0])
			if err != nil || v > maxLimit {
				details = append(details, dto.ErrorDetail{Field: "limit", Message: "Harus berupa bilangan bulat 1 sampai 100"})
			} else {
				limit = v
			}
		}
	}

	return page, limit, details
}

func parsePositiveInt(raw string) (int, error) {
	if strings.HasPrefix(raw, "+") || strings.HasPrefix(raw, "0") {
		return 0, strconv.ErrSyntax
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return 0, strconv.ErrSyntax
	}
	return v, nil
}

func handleServiceError(c *gin.Context, err error) {
	var valErr *service.ValidationError
	if errors.As(err, &valErr) {
		dto.Error(c, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Input tidak valid", valErr.Details...)
		return
	}
	if errors.Is(err, service.ErrNotFound) {
		dto.Error(c, http.StatusNotFound, "NOT_FOUND", "Kelas tidak ditemukan")
		return
	}
	if errors.Is(err, service.ErrStateConflict) {
		dto.Error(c, http.StatusConflict, "STATE_CONFLICT", "Perubahan status tidak dapat dilakukan")
		return
	}
	dto.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kesalahan pada server")
}
