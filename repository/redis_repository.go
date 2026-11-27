package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const deviceOnlineTTL = 5 * time.Minute

type RedisRepository struct {
	client *redis.Client
}

// DeviceState is everything Redis needs for one live device update.
// PostgreSQL is still the source of organization and site information.
type DeviceState struct {
	OrganizationID    string
	SiteID            string
	DeviceID          string
	Payload           string
	SeenAt            time.Time
	OrganizationTotal int64
	SiteTotal         int64
}

// LatestDeviceState is the live data returned to the dashboard.
type LatestDeviceState struct {
	DeviceID string            `json:"device_id"`
	Online   bool              `json:"online"`
	LastSeen string            `json:"last_seen,omitempty"`
	Latest   map[string]string `json:"latest"`
}

func NewRedisRepository(client *redis.Client) *RedisRepository {
	return &RedisRepository{client: client}
}

// DashboardLatest reads every latest-state hash for one organization.
// SCAN is used instead of KEYS because SCAN does not block Redis while it runs.
func (repository *RedisRepository) DashboardLatest(
	ctx context.Context,
	organizationID string,
) ([]LatestDeviceState, error) {
	prefix := fmt.Sprintf("org:%s:device:", organizationID)
	pattern := prefix + "*:latest"

	var latestKeys []string
	iterator := repository.client.Scan(ctx, 0, pattern, 100).Iterator()
	for iterator.Next(ctx) {
		latestKeys = append(latestKeys, iterator.Val())
	}
	if err := iterator.Err(); err != nil {
		return nil, fmt.Errorf("find latest device states: %w", err)
	}

	// Sorting makes the API response stable and easier to read and test.
	sort.Strings(latestKeys)
	states := make([]LatestDeviceState, 0, len(latestKeys))
	for _, latestKey := range latestKeys {
		deviceID, ok := deviceIDFromLatestKey(latestKey, prefix)
		if !ok {
			continue
		}

		onlineKey := fmt.Sprintf("org:%s:device:%s:online", organizationID, deviceID)
		lastSeenKey := fmt.Sprintf("org:%s:device:%s:last_seen", organizationID, deviceID)

		// Read the three values together to reduce Redis network calls.
		pipeline := repository.client.Pipeline()
		latestCommand := pipeline.HGetAll(ctx, latestKey)
		onlineCommand := pipeline.Exists(ctx, onlineKey)
		lastSeenCommand := pipeline.Get(ctx, lastSeenKey)
		if _, err := pipeline.Exec(ctx); err != nil && err != redis.Nil {
			return nil, fmt.Errorf("read latest state for device %s: %w", deviceID, err)
		}

		lastSeen := ""
		if err := lastSeenCommand.Err(); err == nil {
			lastSeen = lastSeenCommand.Val()
		}

		states = append(states, LatestDeviceState{
			DeviceID: deviceID,
			Online:   onlineCommand.Val() == 1,
			LastSeen: lastSeen,
			Latest:   latestCommand.Val(),
		})
	}

	return states, nil
}

func deviceIDFromLatestKey(key string, prefix string) (string, bool) {
	if !strings.HasPrefix(key, prefix) || !strings.HasSuffix(key, ":latest") {
		return "", false
	}

	deviceID := strings.TrimSuffix(strings.TrimPrefix(key, prefix), ":latest")
	return deviceID, deviceID != ""
}

// UpdateDeviceState updates only temporary, live information in Redis.
func (repository *RedisRepository) UpdateDeviceState(
	ctx context.Context,
	state DeviceState,
) error {
	latestKey := fmt.Sprintf("org:%s:device:%s:latest", state.OrganizationID, state.DeviceID)
	onlineKey := fmt.Sprintf("org:%s:device:%s:online", state.OrganizationID, state.DeviceID)
	lastSeenKey := fmt.Sprintf("org:%s:device:%s:last_seen", state.OrganizationID, state.DeviceID)

	organizationHeartbeatsKey := fmt.Sprintf("org:%s:device_heartbeats", state.OrganizationID)
	siteHeartbeatsKey := fmt.Sprintf("org:%s:site:%s:device_heartbeats", state.OrganizationID, state.SiteID)

	latestFields := payloadFields(state.Payload)
	latestFields["payload"] = state.Payload
	latestFields["updated_at"] = state.SeenAt.Format(time.RFC3339)

	// A pipeline sends these Redis commands together in one network trip.
	pipeline := repository.client.Pipeline()
	pipeline.HSet(ctx, latestKey, latestFields)
	pipeline.Set(ctx, onlineKey, "1", deviceOnlineTTL)
	pipeline.Set(ctx, lastSeenKey, state.SeenAt.Format(time.RFC3339), 0)

	// Sorted sets let us count devices seen during the last five minutes.
	score := float64(state.SeenAt.Unix())
	pipeline.ZAdd(ctx, organizationHeartbeatsKey, redis.Z{Score: score, Member: state.DeviceID})
	pipeline.ZAdd(ctx, siteHeartbeatsKey, redis.Z{Score: score, Member: state.DeviceID})
	pipeline.Expire(ctx, organizationHeartbeatsKey, 2*deviceOnlineTTL)
	pipeline.Expire(ctx, siteHeartbeatsKey, 2*deviceOnlineTTL)

	if _, err := pipeline.Exec(ctx); err != nil {
		return fmt.Errorf("save live device state: %w", err)
	}

	return repository.updateSummaries(ctx, state, organizationHeartbeatsKey, siteHeartbeatsKey)
}

// updateSummaries calculates online/offline counts from recent heartbeats.
func (repository *RedisRepository) updateSummaries(
	ctx context.Context,
	state DeviceState,
	organizationHeartbeatsKey string,
	siteHeartbeatsKey string,
) error {
	oldestOnlineTime := state.SeenAt.Add(-deviceOnlineTTL).Unix()
	removeBefore := strconv.FormatInt(oldestOnlineTime, 10)

	// Remove heartbeat entries older than five minutes.
	pipeline := repository.client.Pipeline()
	pipeline.ZRemRangeByScore(ctx, organizationHeartbeatsKey, "-inf", removeBefore)
	pipeline.ZRemRangeByScore(ctx, siteHeartbeatsKey, "-inf", removeBefore)
	organizationOnlineCommand := pipeline.ZCard(ctx, organizationHeartbeatsKey)
	siteOnlineCommand := pipeline.ZCard(ctx, siteHeartbeatsKey)

	if _, err := pipeline.Exec(ctx); err != nil {
		return fmt.Errorf("count online devices: %w", err)
	}

	organizationOnline := organizationOnlineCommand.Val()
	siteOnline := siteOnlineCommand.Val()
	organizationOffline := max(state.OrganizationTotal-organizationOnline, 0)
	siteOffline := max(state.SiteTotal-siteOnline, 0)

	dashboardKey := fmt.Sprintf("org:%s:dashboard:summary", state.OrganizationID)
	siteStatsKey := fmt.Sprintf("org:%s:site:%s:stats", state.OrganizationID, state.SiteID)
	updatedAt := state.SeenAt.Format(time.RFC3339)

	pipeline = repository.client.Pipeline()
	pipeline.HSet(ctx, dashboardKey, map[string]any{
		"online_count":  organizationOnline,
		"offline_count": organizationOffline,
		"updated_at":    updatedAt,
	})
	pipeline.HSet(ctx, siteStatsKey, map[string]any{
		"online_count":  siteOnline,
		"offline_count": siteOffline,
		"updated_at":    updatedAt,
	})
	// Summaries are caches. If telemetry stops, they disappear instead of
	// pretending that an old count is still current.
	pipeline.Expire(ctx, dashboardKey, deviceOnlineTTL)
	pipeline.Expire(ctx, siteStatsKey, deviceOnlineTTL)

	if _, err := pipeline.Exec(ctx); err != nil {
		return fmt.Errorf("save dashboard summaries: %w", err)
	}

	return nil
}

// payloadFields puts top-level JSON values such as temperature and humidity
// into the latest-state hash. The original payload is also stored unchanged.
func payloadFields(payload string) map[string]any {
	fields := make(map[string]any)
	var values map[string]any
	if err := json.Unmarshal([]byte(payload), &values); err != nil {
		return fields
	}

	for name, value := range values {
		switch typedValue := value.(type) {
		case string, float64, bool:
			fields[name] = typedValue
		case nil:
			fields[name] = "null"
		default:
			encodedValue, err := json.Marshal(typedValue)
			if err == nil {
				fields[name] = string(encodedValue)
			}
		}
	}

	return fields
}
