package api

import (
	"net/http"
	"strings"

	"myapp/auth"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PlatformHandler exposes cross-tenant operational views and tightly scoped
// organization management. Every route is protected independently so a tenant
// administrator can never turn a tenant-scoped token into platform access.
type PlatformHandler struct {
	pool *pgxpool.Pool
}

func NewPlatformHandler(pool *pgxpool.Pool) *PlatformHandler {
	return &PlatformHandler{pool: pool}
}

func (h *PlatformHandler) RegisterRoutes(group *gin.RouterGroup) {
	platform := group.Group("/platform")
	platform.Use(h.requireSuperAdmin())
	platform.GET("/overview", h.Overview)
	platform.GET("/organizations", h.Organizations)
	platform.POST("/organizations", h.CreateOrganization)
	platform.GET("/organizations/:id", h.Organization)
	platform.PATCH("/organizations/:id", h.UpdateOrganization)
	platform.GET("/devices", h.Devices)
}

type organizationRequest struct {
	Name                 string  `json:"name"`
	OrganizationType     string  `json:"organization_type"`
	ParentOrganizationID *string `json:"parent_organization_id"`
	Status               string  `json:"status"`
}

func (h *PlatformHandler) Organization(c *gin.Context) {
	var result []byte
	err := h.pool.QueryRow(c.Request.Context(), `
		SELECT to_jsonb(organization)
		FROM organizations AS organization
		WHERE id = $1 AND organization_type <> 'PLATFORM'
	`, c.Param("id")).Scan(&result)
	if err != nil {
		databaseError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func (h *PlatformHandler) CreateOrganization(c *gin.Context) {
	var request organizationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	request.Name = strings.TrimSpace(request.Name)
	request.OrganizationType = strings.ToUpper(strings.TrimSpace(request.OrganizationType))
	if request.Name == "" || (request.OrganizationType != "PARTNER" && request.OrganizationType != "CUSTOMER") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and a valid organization type are required"})
		return
	}
	parentID := nullableID(request.ParentOrganizationID)
	var result []byte
	err := h.pool.QueryRow(c.Request.Context(), `
		INSERT INTO organizations (name, organization_type, parent_organization_id)
		VALUES ($1, $2, $3)
		RETURNING to_jsonb(organizations)
	`, request.Name, request.OrganizationType, parentID).Scan(&result)
	if err != nil {
		databaseError(c, err)
		return
	}
	c.Data(http.StatusCreated, "application/json; charset=utf-8", result)
}

func (h *PlatformHandler) UpdateOrganization(c *gin.Context) {
	var request organizationRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}
	name := strings.TrimSpace(request.Name)
	statusValue := strings.ToUpper(strings.TrimSpace(request.Status))
	organizationType := strings.ToUpper(strings.TrimSpace(request.OrganizationType))
	parentID := nullableID(request.ParentOrganizationID)
	if name == "" || (statusValue != "ACTIVE" && statusValue != "SUSPENDED") || (organizationType != "PARTNER" && organizationType != "CUSTOMER") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name, organization type, and an ACTIVE or SUSPENDED status are required"})
		return
	}
	if parentID == c.Param("id") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "an organization cannot be its own parent"})
		return
	}
	var result []byte
	err := h.pool.QueryRow(c.Request.Context(), `
		UPDATE organizations
		SET name = $1, status = $2, organization_type = $3, parent_organization_id = $4, updated_at = NOW()
		WHERE id = $5 AND organization_type <> 'PLATFORM'
		RETURNING to_jsonb(organizations)
	`, name, statusValue, organizationType, parentID, c.Param("id")).Scan(&result)
	if err != nil {
		databaseError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func nullableID(value *string) any {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	return strings.TrimSpace(*value)
}

func (h *PlatformHandler) requireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		var role, status string
		err := h.pool.QueryRow(c.Request.Context(),
			"SELECT role, status FROM users WHERE id = $1", auth.UserID(c),
		).Scan(&role, &status)
		if err != nil || role != "SUPER_ADMIN" || status != "ACTIVE" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "super admin access required"})
			return
		}
		c.Next()
	}
}

func (h *PlatformHandler) Overview(c *gin.Context) {
	var result []byte
	err := h.pool.QueryRow(c.Request.Context(), `
		SELECT jsonb_build_object(
			'partners', (SELECT COUNT(*) FROM organizations WHERE organization_type = 'PARTNER'),
			'customers', (SELECT COUNT(*) FROM organizations WHERE organization_type = 'CUSTOMER'),
			'active_users', (SELECT COUNT(*) FROM users WHERE status = 'ACTIVE'),
			'total_devices', (SELECT COUNT(*) FROM devices),
			'online_devices', (SELECT COUNT(*) FROM devices WHERE status = 'ONLINE'),
			'offline_devices', (SELECT COUNT(*) FROM devices WHERE status = 'OFFLINE'),
			'gateways', (SELECT COUNT(*) FROM gateways),
			'telemetry_24h', (SELECT COUNT(*) FROM telemetry WHERE time >= NOW() - INTERVAL '24 hours'),
			'critical_alerts', NULL,
			'api_status', 'operational',
			'database_status', 'operational',
			'timescale_status', CASE WHEN EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN 'operational' ELSE 'not configured' END,
			'redis_status', 'unknown',
			'mqtt_status', 'unknown'
		)
	`).Scan(&result)
	if err != nil {
		databaseError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func (h *PlatformHandler) Organizations(c *gin.Context) {
	var result []byte
	err := h.pool.QueryRow(c.Request.Context(), `
		SELECT COALESCE(jsonb_agg(to_jsonb(result) ORDER BY result.created_at DESC), '[]'::jsonb)
		FROM (
			SELECT organization.id, organization.name, organization.organization_type,
				organization.parent_organization_id, organization.status, organization.created_at,
				(SELECT COUNT(*) FROM users WHERE users.organization_id = organization.id) AS user_count,
				(SELECT COUNT(*) FROM devices WHERE devices.organization_id = organization.id) AS device_count,
				(SELECT COUNT(*) FROM sites WHERE sites.organization_id = organization.id) AS site_count
			FROM organizations AS organization
			WHERE organization.organization_type <> 'PLATFORM'
		) result
	`).Scan(&result)
	if err != nil {
		databaseError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}

func (h *PlatformHandler) Devices(c *gin.Context) {
	var result []byte
	err := h.pool.QueryRow(c.Request.Context(), `
		SELECT COALESCE(jsonb_agg(to_jsonb(result) ORDER BY result.updated_at DESC), '[]'::jsonb)
		FROM (
			SELECT device.id, device.device_uid, device.name, device.status,
				device.firmware_version, device.connection_type, device.updated_at,
				organization.id AS organization_id, organization.name AS organization_name,
				gateway.name AS gateway_name
			FROM devices AS device
			JOIN organizations AS organization ON organization.id = device.organization_id
			LEFT JOIN gateways AS gateway ON gateway.id = device.gateway_id
		) result
	`).Scan(&result)
	if err != nil {
		databaseError(c, err)
		return
	}
	c.Data(http.StatusOK, "application/json; charset=utf-8", result)
}
