package handler

import (
	"errors"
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

func (handler *AuthHandler) Register(ctx *gin.Context) {
	var request dto.RegisterRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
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

func (handler *AuthHandler) Login(ctx *gin.Context) {
	var request dto.LoginRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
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
