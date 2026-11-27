// Package demo provides deterministic, opt-in fixtures for local testing.
package demo

import (
	"context"
	"fmt"
	"time"

	"myapp/auth"

	"github.com/jackc/pgx/v5/pgxpool"
)

const DefaultPassword = "DemoClient@2026!"

type organization struct {
	id, name, kind, status string
	parent                 *string
}

type tenantResource struct {
	id, organizationID, name string
}

type gateway struct {
	id, organizationID, siteID, uid, name, status string
}

type device struct {
	id, organizationID, siteID, gatewayID, categoryID string
	uid, name, status, firmware, connection            string
}

func ref(value string) *string { return &value }

func optionalString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

var organizations = []organization{
	{"10000000-0000-4000-8000-000000000001", "Nimbus Channel Partners", "PARTNER", "ACTIVE", nil},
	{"10000000-0000-4000-8000-000000000002", "Aether Systems", "PARTNER", "ACTIVE", nil},
	{"10000000-0000-4000-8000-000000000011", "Helio Manufacturing", "CUSTOMER", "ACTIVE", ref("10000000-0000-4000-8000-000000000001")},
	{"10000000-0000-4000-8000-000000000012", "Northstar Cold Chain", "CUSTOMER", "ACTIVE", ref("10000000-0000-4000-8000-000000000001")},
	{"10000000-0000-4000-8000-000000000013", "Verdant Foods", "CUSTOMER", "SUSPENDED", ref("10000000-0000-4000-8000-000000000001")},
	{"10000000-0000-4000-8000-000000000014", "Orion Energy Labs", "CUSTOMER", "ACTIVE", ref("10000000-0000-4000-8000-000000000002")},
	{"10000000-0000-4000-8000-000000000015", "BluePeak Logistics", "CUSTOMER", "ACTIVE", nil},
}

var sites = []tenantResource{
	{"30000000-0000-4000-8000-000000000001", organizations[2].id, "Pune Assembly Plant"},
	{"30000000-0000-4000-8000-000000000002", organizations[3].id, "Mumbai Cold Store"},
	{"30000000-0000-4000-8000-000000000003", organizations[4].id, "Nashik Processing Unit"},
	{"30000000-0000-4000-8000-000000000004", organizations[5].id, "Bengaluru Research Lab"},
	{"30000000-0000-4000-8000-000000000005", organizations[6].id, "Delhi Distribution Hub"},
}

var categories = []tenantResource{
	{"40000000-0000-4000-8000-000000000001", organizations[2].id, "Industrial Sensor"},
	{"40000000-0000-4000-8000-000000000002", organizations[3].id, "Cold Chain Sensor"},
	{"40000000-0000-4000-8000-000000000003", organizations[4].id, "Process Monitor"},
	{"40000000-0000-4000-8000-000000000004", organizations[5].id, "Energy Monitor"},
	{"40000000-0000-4000-8000-000000000005", organizations[6].id, "Fleet Tracker"},
}

var gateways = []gateway{
	{"50000000-0000-4000-8000-000000000001", organizations[2].id, sites[0].id, "DEMO-GW-PUNE-01", "Assembly Gateway", "ONLINE"},
	{"50000000-0000-4000-8000-000000000002", organizations[3].id, sites[1].id, "DEMO-GW-MUM-01", "Cold Store Gateway", "ONLINE"},
	{"50000000-0000-4000-8000-000000000003", organizations[4].id, sites[2].id, "DEMO-GW-NAS-01", "Processing Gateway", "OFFLINE"},
	{"50000000-0000-4000-8000-000000000004", organizations[5].id, sites[3].id, "DEMO-GW-BLR-01", "Lab Gateway", "ONLINE"},
	{"50000000-0000-4000-8000-000000000005", organizations[6].id, sites[4].id, "DEMO-GW-DEL-01", "Distribution Gateway", "MAINTENANCE"},
}

var devices = []device{
	{"60000000-0000-4000-8000-000000000001", organizations[2].id, sites[0].id, gateways[0].id, categories[0].id, "DEMO-PLC-001", "Press Line PLC", "ONLINE", "3.4.1", "MQTT"},
	{"60000000-0000-4000-8000-000000000002", organizations[2].id, sites[0].id, gateways[0].id, categories[0].id, "DEMO-VIB-002", "Motor Vibration Sensor", "ONLINE", "2.8.0", "GATEWAY"},
	{"60000000-0000-4000-8000-000000000003", organizations[2].id, sites[0].id, gateways[0].id, categories[0].id, "DEMO-TMP-003", "Paint Booth Temperature", "OFFLINE", "2.7.5", "GATEWAY"},
	{"60000000-0000-4000-8000-000000000004", organizations[3].id, sites[1].id, gateways[1].id, categories[1].id, "DEMO-COLD-001", "Freezer Zone A", "ONLINE", "1.9.2", "MQTT"},
	{"60000000-0000-4000-8000-000000000005", organizations[3].id, sites[1].id, gateways[1].id, categories[1].id, "DEMO-COLD-002", "Freezer Zone B", "ONLINE", "1.9.2", "MQTT"},
	{"60000000-0000-4000-8000-000000000006", organizations[3].id, sites[1].id, gateways[1].id, categories[1].id, "DEMO-DOOR-003", "Loading Door Sensor", "OFFLINE", "1.2.0", "GATEWAY"},
	{"60000000-0000-4000-8000-000000000007", organizations[4].id, sites[2].id, gateways[2].id, categories[2].id, "DEMO-MIX-001", "Mixer Monitor", "DISABLED", "4.0.0", "MQTT"},
	{"60000000-0000-4000-8000-000000000008", organizations[4].id, sites[2].id, gateways[2].id, categories[2].id, "DEMO-HUM-002", "Packaging Humidity", "OFFLINE", "2.1.4", "GATEWAY"},
	{"60000000-0000-4000-8000-000000000009", organizations[5].id, sites[3].id, gateways[3].id, categories[3].id, "DEMO-PWR-001", "Solar Inverter Meter", "ONLINE", "5.2.1", "MQTT"},
	{"60000000-0000-4000-8000-000000000010", organizations[5].id, sites[3].id, gateways[3].id, categories[3].id, "DEMO-PWR-002", "Battery Bank Meter", "ONLINE", "5.2.1", "HTTP"},
	{"60000000-0000-4000-8000-000000000011", organizations[6].id, sites[4].id, gateways[4].id, categories[4].id, "DEMO-FLEET-001", "Truck Tracker 14", "MAINTENANCE", "3.0.7", "MQTT"},
	{"60000000-0000-4000-8000-000000000012", organizations[6].id, sites[4].id, gateways[4].id, categories[4].id, "DEMO-FLEET-002", "Truck Tracker 22", "ONLINE", "3.0.7", "MQTT"},
}

// Seed creates or refreshes deterministic fixtures. It only deletes telemetry
// attached to the fixed DEMO device IDs and never removes user-created data.
func Seed(ctx context.Context, pool *pgxpool.Pool) error {
	passwordHash, err := auth.PassHash(DefaultPassword)
	if err != nil {
		return fmt.Errorf("hash demo password: %w", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, item := range organizations {
		_, err = tx.Exec(ctx, `INSERT INTO organizations (id, name, organization_type, parent_organization_id, status)
			VALUES ($1, $2, $3, $4, $5) ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name,
			organization_type = EXCLUDED.organization_type, parent_organization_id = EXCLUDED.parent_organization_id,
			status = EXCLUDED.status, updated_at = NOW()`, item.id, item.name, item.kind, optionalString(item.parent), item.status)
		if err != nil {
			return fmt.Errorf("seed organization %s: %w", item.name, err)
		}
	}

	for index, item := range organizations {
		email := fmt.Sprintf("client%d@demo.nephos.local", index+1)
		name := item.name + " Admin"
		userStatus := "ACTIVE"
		if item.status == "SUSPENDED" {
			userStatus = "INACTIVE"
		}
		_, err = tx.Exec(ctx, `INSERT INTO users (organization_id, name, email, password_hash, role, status)
			VALUES ($1, $2, $3, $4, 'ADMIN', $5) ON CONFLICT (email) DO UPDATE SET
			organization_id = EXCLUDED.organization_id, name = EXCLUDED.name, password_hash = EXCLUDED.password_hash,
			role = 'ADMIN', status = EXCLUDED.status, updated_at = NOW()`, item.id, name, email, passwordHash, userStatus)
		if err != nil {
			return fmt.Errorf("seed user %s: %w", email, err)
		}
	}

	for _, item := range sites {
		_, err = tx.Exec(ctx, `INSERT INTO sites (id, organization_id, name, description) VALUES ($1, $2, $3, 'Nephos demo fixture')
			ON CONFLICT (id) DO UPDATE SET organization_id = EXCLUDED.organization_id, name = EXCLUDED.name,
			description = EXCLUDED.description, updated_at = NOW()`, item.id, item.organizationID, item.name)
		if err != nil {
			return fmt.Errorf("seed site %s: %w", item.name, err)
		}
	}
	for _, item := range categories {
		_, err = tx.Exec(ctx, `INSERT INTO device_categories (id, organization_id, name, description) VALUES ($1, $2, $3, 'Nephos demo fixture')
			ON CONFLICT (id) DO UPDATE SET organization_id = EXCLUDED.organization_id, name = EXCLUDED.name,
			description = EXCLUDED.description, updated_at = NOW()`, item.id, item.organizationID, item.name)
		if err != nil {
			return fmt.Errorf("seed category %s: %w", item.name, err)
		}
	}
	for _, item := range gateways {
		_, err = tx.Exec(ctx, `INSERT INTO gateways (id, organization_id, site_id, gateway_uid, name, status)
			VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT (id) DO UPDATE SET organization_id = EXCLUDED.organization_id,
			site_id = EXCLUDED.site_id, gateway_uid = EXCLUDED.gateway_uid, name = EXCLUDED.name,
			status = EXCLUDED.status, updated_at = NOW()`, item.id, item.organizationID, item.siteID, item.uid, item.name, item.status)
		if err != nil {
			return fmt.Errorf("seed gateway %s: %w", item.name, err)
		}
	}
	for _, item := range devices {
		_, err = tx.Exec(ctx, `INSERT INTO devices (id, organization_id, site_id, gateway_id, category_id, device_uid, name, status, firmware_version, connection_type)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (id) DO UPDATE SET organization_id = EXCLUDED.organization_id,
			site_id = EXCLUDED.site_id, gateway_id = EXCLUDED.gateway_id, category_id = EXCLUDED.category_id,
			device_uid = EXCLUDED.device_uid, name = EXCLUDED.name, status = EXCLUDED.status,
			firmware_version = EXCLUDED.firmware_version, connection_type = EXCLUDED.connection_type, updated_at = NOW()`, item.id, item.organizationID,
			item.siteID, item.gatewayID, item.categoryID, item.uid, item.name, item.status, item.firmware, item.connection)
		if err != nil {
			return fmt.Errorf("seed device %s: %w", item.name, err)
		}
	}

	for _, item := range devices {
		if _, err = tx.Exec(ctx, "DELETE FROM telemetry WHERE device_id = $1", item.id); err != nil {
			return err
		}
		for reading := 0; reading < 4; reading++ {
			at := time.Now().UTC().Add(-time.Duration(reading*3) * time.Hour)
			value := 20.0 + float64(reading) + float64(len(item.name)%7)
			_, err = tx.Exec(ctx, `INSERT INTO telemetry (time, organization_id, device_id, metric_key, value_number, quality, message_id)
				VALUES ($1, $2, $3, 'temperature', $4, 'GOOD', $5)`, at, item.organizationID, item.id, value, fmt.Sprintf("demo-%s-%d", item.uid, reading))
			if err != nil {
				return fmt.Errorf("seed telemetry for %s: %w", item.name, err)
			}
		}
	}
	return tx.Commit(ctx)
}

