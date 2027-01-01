package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"go-skill-up/internal/dto"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	service *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{service: authService}
}

// Register creates a Student account.
// @Summary Register a Student
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Student registration"
// @Success 201 {object} dto.RegisterResponse
// @Failure 409 {object} dto.APIErrorResponse "EMAIL_EXISTS"
// @Failure 422 {object} dto.APIErrorResponse "VALIDATION_ERROR"
// @Failure 500 {object} dto.APIErrorResponse "INTERNAL_ERROR"
// @Router /api/v1/auth/register [post]
func (handler *AuthHandler) Register(ctx *gin.Context) {
	var request dto.RegisterRequest
	if err := decodeAuthRequest(ctx, &request); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"success": false, "error": gin.H{"code": "VALIDATION_ERROR", "message": "Invalid registration input"}})
		return
	}

	user, err := handler.service.Register(ctx.Request.Context(), request)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidRegistration):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"success": false, "error": gin.H{"code": "VALIDATION_ERROR", "message": "Invalid registration input"}})
		case errors.Is(err, repository.ErrEmailExists):
			ctx.JSON(http.StatusConflict, gin.H{"success": false, "error": gin.H{"code": "EMAIL_EXISTS", "message": "Email already exists"}})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"code": "INTERNAL_ERROR", "message": "Internal server error"}})
		}
		return
	}
	ctx.JSON(http.StatusCreated, user)
}

// Login returns an access token for an Admin or Student.
// @Summary Log in
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Credentials"
// @Success 200 {object} dto.LoginResponse
// @Failure 401 {object} dto.APIErrorResponse "INVALID_CREDENTIALS"
// @Failure 422 {object} dto.APIErrorResponse "VALIDATION_ERROR"
// @Failure 500 {object} dto.APIErrorResponse "INTERNAL_ERROR"
// @Router /api/v1/auth/login [post]
func (handler *AuthHandler) Login(ctx *gin.Context) {
	var request dto.LoginRequest
	if err := decodeAuthRequest(ctx, &request); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{"success": false, "error": gin.H{"code": "VALIDATION_ERROR", "message": "Invalid login input"}})
		return
	}

	response, err := handler.service.Login(ctx.Request.Context(), request)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidLogin):
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{"success": false, "error": gin.H{"code": "VALIDATION_ERROR", "message": "Invalid login input"}})
		case errors.Is(err, service.ErrInvalidCredentials):
			ctx.JSON(http.StatusUnauthorized, gin.H{"success": false, "error": gin.H{"code": "INVALID_CREDENTIALS", "message": "Invalid email or password"}})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": gin.H{"code": "INTERNAL_ERROR", "message": "Internal server error"}})
		}
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// decodeAuthRequest rejects fields outside an auth request DTO.
func decodeAuthRequest(ctx *gin.Context, request any) error {
	decoder := json.NewDecoder(ctx.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(request); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("unexpected content after auth request")
	}
	return nil
}
