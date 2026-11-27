package api

import (
	"net/http"

	"myapp/auth"
	"myapp/repository"

	"github.com/gin-gonic/gin"
)

// DashboardHandler serves live dashboard data from Redis.
type DashboardHandler struct {
	redisRepository *repository.RedisRepository
}

func NewDashboardHandler(redisRepository *repository.RedisRepository) *DashboardHandler {
	return &DashboardHandler{redisRepository: redisRepository}
}

// DashboardLatest handles GET /api/v1/dashboard/latest.
func (handler *DashboardHandler) DashboardLatest(c *gin.Context) {
	organizationID := auth.OrganizationID(c)
	if organizationID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "organization is missing from token"})
		return
	}

	devices, err := handler.redisRepository.DashboardLatest(
		c.Request.Context(),
		organizationID,
	)
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "live dashboard data is temporarily unavailable"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"devices": devices,
		"count":   len(devices),
	})
}
