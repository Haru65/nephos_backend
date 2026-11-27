package auth

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	OrganizationName string `json:"organization_name" binding:"required"`
	Name             string `json:"name" binding:"required"`
	Email            string `json:"email" binding:"required"`
	Password         string `json:"password" binding:"required"`
}

func (h *Handler) Login(c *gin.Context) {
	var request LoginRequest

	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request",
		})
		return
	}

	token, err := h.service.Login(
		c.Request.Context(),
		request.Email,
		request.Password,
	)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid credentials",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": token,
	})
}

func (h *Handler) Register(c *gin.Context) {
	var request RegisterRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	token, err := h.service.Register(
		c.Request.Context(),
		request.OrganizationName,
		request.Name,
		request.Email,
		request.Password,
	)
	if err != nil {
		message := err.Error()
		if message != "organization and name are required" &&
			message != "a valid email is required" &&
			message != "password must have at least 8 characters" {
			message = "could not create workspace; the email may already be registered"
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"access_token": token})
}

func (h *Handler) Me(c *gin.Context) {
	userID := UserID(c)
	user, err := h.service.User(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"id":              user.ID,
		"organization_id": user.OrganizationID,
		"name":            user.Name,
		"email":           user.Email,
		"role":            user.Role,
		"status":          user.Status,
	})
}

func (h *Handler) Refresh(c *gin.Context) {
	user, err := h.service.User(c.Request.Context(), UserID(c))
	if err != nil || user.Status != "ACTIVE" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user is inactive or unavailable"})
		return
	}
	token, err := GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not refresh token"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"access_token": token})
}
