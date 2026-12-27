// Package dto defines request, response, and error envelopes for the HTTP API.
package dto

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type APIResponse struct {
	Success bool            `json:"success"`
	Data    any             `json:"data"`
	Meta    *PaginationMeta `json:"meta,omitempty"`
}

type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type APIErrorBody struct {
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Details []ErrorDetail `json:"details,omitempty"`
}

type APIErrorResponse struct {
	Success bool         `json:"success"`
	Error   APIErrorBody `json:"error"`
}

func Success(c *gin.Context, status int, data any) {
	c.JSON(status, APIResponse{
		Success: true,
		Data:    data,
	})
}

func SuccessList(c *gin.Context, data any, meta PaginationMeta) {
	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Data:    data,
		Meta:    &meta,
	})
}

func Error(c *gin.Context, status int, code, message string, details ...ErrorDetail) {
	c.JSON(status, APIErrorResponse{
		Success: false,
		Error: APIErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

func NewPaginationMeta(page, limit int, total int64) PaginationMeta {
	totalPages := 0
	if total > 0 && limit > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}
	return PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
	}
}
