package model

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// CreateDeviceReferenceTables creates the tables referenced by devices.
// They must exist before CreateDevicesTable adds its foreign keys.
func CreateDeviceReferenceTables(pool *pgxpool.Pool) error {
	_, err := pool.Exec(
		context.Background(),
		`
		CREATE TABLE IF NOT EXISTS sites (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			organization_id UUID NOT NULL
				REFERENCES organizations(id)
				ON DELETE CASCADE,
			name VARCHAR(150) NOT NULL,
			description TEXT,
			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (organization_id, name)
		);

		CREATE INDEX IF NOT EXISTS idx_sites_organization
			ON sites(organization_id);

		CREATE TABLE IF NOT EXISTS areas (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			organization_id UUID NOT NULL
				REFERENCES organizations(id)
				ON DELETE CASCADE,
			site_id UUID NOT NULL
				REFERENCES sites(id)
				ON DELETE CASCADE,
			name VARCHAR(150) NOT NULL,
			description TEXT,
			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (site_id, name)
		);

		CREATE INDEX IF NOT EXISTS idx_areas_organization
			ON areas(organization_id);

		CREATE INDEX IF NOT EXISTS idx_areas_site
			ON areas(site_id);

		CREATE TABLE IF NOT EXISTS gateways (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			organization_id UUID NOT NULL
				REFERENCES organizations(id)
				ON DELETE CASCADE,
			site_id UUID
				REFERENCES sites(id)
				ON DELETE SET NULL,
			area_id UUID
				REFERENCES areas(id)
				ON DELETE SET NULL,
			gateway_uid VARCHAR(100) NOT NULL UNIQUE,
			name VARCHAR(150) NOT NULL,
			status VARCHAR(30) NOT NULL DEFAULT 'OFFLINE'
				CHECK (status IN ('ONLINE', 'OFFLINE', 'INACTIVE', 'MAINTENANCE', 'DISABLED')),
			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE INDEX IF NOT EXISTS idx_gateways_organization
			ON gateways(organization_id);

		CREATE INDEX IF NOT EXISTS idx_gateways_site
			ON gateways(site_id);

		CREATE TABLE IF NOT EXISTS device_categories (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			organization_id UUID NOT NULL
				REFERENCES organizations(id)
				ON DELETE CASCADE,
			name VARCHAR(100) NOT NULL,
			description TEXT,
			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			UNIQUE (organization_id, name)
		);

		CREATE INDEX IF NOT EXISTS idx_device_categories_organization
			ON device_categories(organization_id);
		`,
	)

	return err
}
