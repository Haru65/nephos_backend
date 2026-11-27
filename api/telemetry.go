package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"myapp/auth"
)

type TelemetryRequest struct {
	Time         *time.Time     `json:"time"`
	DeviceID     string         `json:"device_id" binding:"required"`
	MetricKey    string         `json:"metric_key" binding:"required"`
	ValueNumber  *float64       `json:"value_number"`
	ValueText    *string        `json:"value_text"`
	ValueBoolean *bool          `json:"value_boolean"`
	Quality      string         `json:"quality"`
	MessageID    string         `json:"message_id"`
	Metadata     map[string]any `json:"metadata"`
}

func (h *Handler) CreateTelemetry(c *gin.Context) {
	var request TelemetryRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "device_id and metric_key are required"})
		return
	}
	valueCount := 0
	if request.ValueNumber != nil {
		valueCount++
	}
	if request.ValueText != nil {
		valueCount++
	}
	if request.ValueBoolean != nil {
		valueCount++
	}
	if valueCount != 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide exactly one telemetry value"})
		return
	}
	measuredAt := time.Now().UTC()
	if request.Time != nil {
		measuredAt = request.Time.UTC()
	}
	query := `
		INSERT INTO telemetry (
			time, organization_id, device_id, metric_key,
			value_number, value_text, value_boolean, quality, message_id, metadata
		)
		SELECT $1, $2, id, $4, $5, $6, $7, NULLIF($8, ''), NULLIF($9, ''), $10
		FROM devices
		WHERE id = $3 AND organization_id = $2
		RETURNING to_jsonb(telemetry)
	`
	metadata := request.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	h.writeJSONQuery(
		c,
		http.StatusCreated,
		query,
		measuredAt,
		auth.OrganizationID(c),
		request.DeviceID,
		strings.TrimSpace(request.MetricKey),
		request.ValueNumber,
		request.ValueText,
		request.ValueBoolean,
		request.Quality,
		request.MessageID,
		metadata,
	)
}

func (h *Handler) ListTelemetry(c *gin.Context) {
	limit := 100
	if rawLimit := c.Query("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 || parsed > 1000 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be between 1 and 1000"})
			return
		}
		limit = parsed
	}

	conditions := []string{"organization_id = $1"}
	args := []any{auth.OrganizationID(c)}
	addFilter := func(column string, value string) {
		if value != "" {
			args = append(args, value)
			conditions = append(conditions, fmt.Sprintf("%s = $%d", column, len(args)))
		}
	}
	addFilter("device_id", c.Query("device_id"))
	addFilter("metric_key", c.Query("metric_key"))
	if from := c.Query("from"); from != "" {
		parsed, err := time.Parse(time.RFC3339, from)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "from must be RFC3339"})
			return
		}
		args = append(args, parsed)
		conditions = append(conditions, fmt.Sprintf("time >= $%d", len(args)))
	}
	if to := c.Query("to"); to != "" {
		parsed, err := time.Parse(time.RFC3339, to)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "to must be RFC3339"})
			return
		}
		args = append(args, parsed)
		conditions = append(conditions, fmt.Sprintf("time <= $%d", len(args)))
	}
	args = append(args, limit)
	query := fmt.Sprintf(`
		SELECT COALESCE(jsonb_agg(to_jsonb(result) ORDER BY result.time DESC), '[]'::jsonb)
		FROM (
			SELECT * FROM telemetry
			WHERE %s
			ORDER BY time DESC
			LIMIT $%d
		) result
	`, strings.Join(conditions, " AND "), len(args))
	h.writeJSONQuery(c, http.StatusOK, query, args...)
}
