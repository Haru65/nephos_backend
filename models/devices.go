package model

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateDevicesTable(pool *pgxpool.Pool) error {

	_, err := pool.Exec(
		context.Background(),
		`
		CREATE TABLE IF NOT EXISTS devices (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

			organization_id UUID NOT NULL
				REFERENCES organizations(id)
				ON DELETE RESTRICT,

			site_id UUID
				REFERENCES sites(id)
				ON DELETE SET NULL,

			area_id UUID
				REFERENCES areas(id)
				ON DELETE SET NULL,

			gateway_id UUID
				REFERENCES gateways(id)
				ON DELETE SET NULL,

			category_id UUID NOT NULL
				REFERENCES device_categories(id)
				ON DELETE RESTRICT,

			device_uid VARCHAR(100) NOT NULL UNIQUE,

			name VARCHAR(150) NOT NULL,

			serial_number VARCHAR(100),

			manufacturer VARCHAR(100),

			model VARCHAR(100),

			status VARCHAR(30) NOT NULL DEFAULT 'OFFLINE'
				CHECK (
					status IN (
						'ONLINE',
						'OFFLINE',
						'INACTIVE',
						'MAINTENANCE',
						'DISABLED'
					)
				),

			firmware_version VARCHAR(50),

			connection_type VARCHAR(30) NOT NULL DEFAULT 'MQTT'
				CHECK (
					connection_type IN (
						'MQTT',
						'HTTP',
						'GATEWAY',
						'OTHER'
					)
				),

			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE INDEX IF NOT EXISTS idx_devices_organization
			ON devices(organization_id);

		CREATE INDEX IF NOT EXISTS idx_devices_site
			ON devices(site_id);

		CREATE INDEX IF NOT EXISTS idx_devices_status
			ON devices(organization_id, status);

		CREATE INDEX IF NOT EXISTS idx_devices_category
			ON devices(category_id);
		`,
	)

	return err
}
