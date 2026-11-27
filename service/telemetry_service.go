package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"myapp/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TelemetryService struct {
	redisRepository *repository.RedisRepository
	database        *pgxpool.Pool
}

func NewTelemetryService(
	redisRepository *repository.RedisRepository,
	database *pgxpool.Pool,
) *TelemetryService {
	return &TelemetryService{
		redisRepository: redisRepository,
		database:        database,
	}
}

// UpdateDeviceState looks up permanent device information in PostgreSQL,
// then sends only the live state to Redis.
func (service *TelemetryService) UpdateDeviceState(
	ctx context.Context,
	deviceUID string,
	payload string,
) error {
	deviceUID = strings.TrimSpace(deviceUID)
	if deviceUID == "" {
		return fmt.Errorf("device UID is empty")
	}
	if strings.TrimSpace(payload) == "" {
		return fmt.Errorf("telemetry payload is empty")
	}

	device, err := service.findDevice(ctx, deviceUID)
	if err != nil {
		return err
	}

	return service.redisRepository.UpdateDeviceState(ctx, repository.DeviceState{
		OrganizationID:    device.organizationID,
		SiteID:            device.siteID,
		DeviceID:          device.deviceID,
		Payload:           payload,
		SeenAt:            time.Now().UTC(),
		OrganizationTotal: device.organizationTotal,
		SiteTotal:         device.siteTotal,
	})
}

type deviceDetails struct {
	deviceID          string
	organizationID    string
	siteID            string
	organizationTotal int64
	siteTotal         int64
}

// findDevice prevents an MQTT message from choosing its own organization.
// The device UID from the MQTT topic is matched with the devices table.
func (service *TelemetryService) findDevice(
	ctx context.Context,
	deviceUID string,
) (deviceDetails, error) {
	const query = `
		SELECT
			d.id::text,
			d.organization_id::text,
			COALESCE(d.site_id::text, 'unassigned'),
			(SELECT COUNT(*) FROM devices organization_device
			 WHERE organization_device.organization_id = d.organization_id),
			(SELECT COUNT(*) FROM devices site_device
			 WHERE site_device.organization_id = d.organization_id
			 AND site_device.site_id IS NOT DISTINCT FROM d.site_id)
		FROM devices d
		WHERE d.device_uid = $1
	`

	var device deviceDetails
	err := service.database.QueryRow(ctx, query, deviceUID).Scan(
		&device.deviceID,
		&device.organizationID,
		&device.siteID,
		&device.organizationTotal,
		&device.siteTotal,
	)
	if err != nil {
		return deviceDetails{}, fmt.Errorf("find device UID %q: %w", deviceUID, err)
	}

	return device, nil
}
