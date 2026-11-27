package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"myapp/auth"
)

type ResourceSpec struct {
	Table    string
	Allowed  map[string]bool
	Required []string
}

type Handler struct {
	pool      *pgxpool.Pool
	resources map[string]ResourceSpec
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{
		pool: pool,
		resources: map[string]ResourceSpec{
			"sites": {
				Table:    "sites",
				Allowed:  fields("name", "description", "metadata"),
				Required: []string{"name"},
			},
			"areas": {
				Table:    "areas",
				Allowed:  fields("site_id", "name", "description", "metadata"),
				Required: []string{"site_id", "name"},
			},
			"gateways": {
				Table:    "gateways",
				Allowed:  fields("site_id", "area_id", "gateway_uid", "name", "status", "metadata"),
				Required: []string{"gateway_uid", "name"},
			},
			"categories": {
				Table:    "device_categories",
				Allowed:  fields("name", "description", "metadata"),
				Required: []string{"name"},
			},
			"devices": {
				Table: "devices",
				Allowed: fields(
					"site_id", "area_id", "gateway_id", "category_id", "device_uid", "name",
					"serial_number", "manufacturer", "model", "status", "firmware_version",
					"connection_type", "metadata",
				),
				Required: []string{"category_id", "device_uid", "name"},
			},
		},
	}
}

func fields(names ...string) map[string]bool {
	result := make(map[string]bool, len(names))
	for _, name := range names {
		result[name] = true
	}
	return result
}

func (h *Handler) RegisterRoutes(group *gin.RouterGroup) {
	for resource := range h.resources {
		name := resource
		group.GET("/"+name, withResource(name, h.List))
		group.POST("/"+name, withResource(name, h.Create))
		group.GET("/"+name+"/:id", withResource(name, h.Get))
		group.PATCH("/"+name+"/:id", withResource(name, h.Update))
		group.DELETE("/"+name+"/:id", withResource(name, h.Delete))
	}
}

func withResource(name string, handler gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Params = append(c.Params, gin.Param{Key: "resource", Value: name})
		handler(c)
	}
}

func (h *Handler) resource(c *gin.Context) (ResourceSpec, bool) {
	spec, ok := h.resources[c.Param("resource")]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
	}
	return spec, ok
}

func (h *Handler) List(c *gin.Context) {
	spec, ok := h.resource(c)
	if !ok {
		return
	}
	query := fmt.Sprintf(`
		SELECT COALESCE(jsonb_agg(to_jsonb(result) ORDER BY result.created_at DESC), '[]'::jsonb)
		FROM (SELECT * FROM %s WHERE organization_id = $1) result
	`, spec.Table)
	h.writeJSONQuery(c, http.StatusOK, query, auth.OrganizationID(c))
}

func (h *Handler) Get(c *gin.Context) {
	spec, ok := h.resource(c)
	if !ok {
		return
	}
	query := fmt.Sprintf(`SELECT to_jsonb(result) FROM (SELECT * FROM %s WHERE id = $1 AND organization_id = $2) result`, spec.Table)
	h.writeJSONQuery(c, http.StatusOK, query, c.Param("id"), auth.OrganizationID(c))
}

func (h *Handler) Create(c *gin.Context) {
	spec, ok := h.resource(c)
	if !ok {
		return
	}
	payload, ok := h.payload(c, spec, true)
	if !ok {
		return
	}
	if !h.validateReferences(c, payload) {
		return
	}

	columns := sortedKeys(payload)
	values := make([]any, 0, len(columns)+1)
	placeholders := make([]string, 0, len(columns)+1)
	for index, column := range columns {
		values = append(values, payload[column])
		placeholders = append(placeholders, fmt.Sprintf("$%d", index+1))
	}
	columns = append(columns, "organization_id")
	values = append(values, auth.OrganizationID(c))
	placeholders = append(placeholders, fmt.Sprintf("$%d", len(values)))

	query := fmt.Sprintf(
		"INSERT INTO %s (%s) VALUES (%s) RETURNING to_jsonb(%s)",
		spec.Table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
		spec.Table,
	)
	h.writeJSONQuery(c, http.StatusCreated, query, values...)
}

func (h *Handler) Update(c *gin.Context) {
	spec, ok := h.resource(c)
	if !ok {
		return
	}
	payload, ok := h.payload(c, spec, false)
	if !ok {
		return
	}
	if len(payload) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least one field is required"})
		return
	}
	if !h.validateReferences(c, payload) {
		return
	}

	columns := sortedKeys(payload)
	values := make([]any, 0, len(columns)+2)
	assignments := make([]string, 0, len(columns)+1)
	for index, column := range columns {
		values = append(values, payload[column])
		assignments = append(assignments, fmt.Sprintf("%s = $%d", column, index+1))
	}
	assignments = append(assignments, "updated_at = NOW()")
	values = append(values, c.Param("id"), auth.OrganizationID(c))
	query := fmt.Sprintf(
		"UPDATE %s SET %s WHERE id = $%d AND organization_id = $%d RETURNING to_jsonb(%s)",
		spec.Table,
		strings.Join(assignments, ", "),
		len(values)-1,
		len(values),
		spec.Table,
	)
	h.writeJSONQuery(c, http.StatusOK, query, values...)
}

func (h *Handler) Delete(c *gin.Context) {
	spec, ok := h.resource(c)
	if !ok {
		return
	}
	query := fmt.Sprintf("DELETE FROM %s WHERE id = $1 AND organization_id = $2", spec.Table)
	result, err := h.pool.Exec(c.Request.Context(), query, c.Param("id"), auth.OrganizationID(c))
	if err != nil {
		databaseError(c, err)
		return
	}
	if result.RowsAffected() == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "record not found"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) payload(c *gin.Context, spec ResourceSpec, requireFields bool) (map[string]any, bool) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return nil, false
	}
	for key, value := range payload {
		if !spec.Allowed[key] {
			c.JSON(http.StatusBadRequest, gin.H{"error": "unknown field: " + key})
			return nil, false
		}
		if key == "metadata" {
			encoded, err := json.Marshal(value)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid metadata"})
				return nil, false
			}
			payload[key] = string(encoded)
		}
	}
	if requireFields {
		for _, field := range spec.Required {
			value, exists := payload[field]
			if !exists || value == nil || strings.TrimSpace(fmt.Sprint(value)) == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": field + " is required"})
				return nil, false
			}
		}
	}
	return payload, true
}

func (h *Handler) writeJSONQuery(c *gin.Context, status int, query string, args ...any) {
	var raw []byte
	if err := h.pool.QueryRow(c.Request.Context(), query, args...).Scan(&raw); err != nil {
		databaseError(c, err)
		return
	}
	c.Data(status, "application/json; charset=utf-8", raw)
}

func sortedKeys(payload map[string]any) []string {
	keys := make([]string, 0, len(payload))
	for key := range payload {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func (h *Handler) validateReferences(c *gin.Context, payload map[string]any) bool {
	references := map[string]string{
		"site_id":     "sites",
		"area_id":     "areas",
		"gateway_id":  "gateways",
		"category_id": "device_categories",
	}
	for field, table := range references {
		value, exists := payload[field]
		if !exists || value == nil {
			continue
		}
		identifier, ok := value.(string)
		if !ok || strings.TrimSpace(identifier) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": field + " must be a UUID string"})
			return false
		}
		query := fmt.Sprintf("SELECT EXISTS (SELECT 1 FROM %s WHERE id = $1 AND organization_id = $2)", table)
		var valid bool
		if err := h.pool.QueryRow(c.Request.Context(), query, identifier, auth.OrganizationID(c)).Scan(&valid); err != nil || !valid {
			c.JSON(http.StatusBadRequest, gin.H{"error": field + " does not belong to this organization"})
			return false
		}
	}
	return true
}

func databaseError(c *gin.Context, err error) {
	message := "database operation failed"
	status := http.StatusBadRequest
	if strings.Contains(err.Error(), "no rows") {
		message = "record not found"
		status = http.StatusNotFound
	}
	c.JSON(status, gin.H{"error": message})
}
