package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/example/event-registration-api/internal/pkg/response"
	"github.com/example/event-registration-api/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type credentialsRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var request credentialsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "username and password are required")
		return
	}

	user, err := h.authService.Register(c.Request.Context(), request.Username, request.Password)
	if err != nil {
		status, _ := statusForError(err)
		response.Error(c, status, err.Error())
		return
	}
	response.JSON(c, http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var request credentialsRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.BadRequest(c, "username and password are required")
		return
	}

	result, err := h.authService.Login(c.Request.Context(), request.Username, request.Password)
	if err != nil {
		status, _ := statusForError(err)
		response.Error(c, status, err.Error())
		return
	}
	response.JSON(c, http.StatusOK, result)
}
