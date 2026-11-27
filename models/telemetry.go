package model

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateTelemetryTable(pool *pgxpool.Pool) error {

	_, err := pool.Exec(
		context.Background(),
		`
		CREATE TABLE IF NOT EXISTS telemetry (
			time TIMESTAMPTZ NOT NULL,

			received_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

			organization_id UUID NOT NULL
				REFERENCES organizations(id)
				ON DELETE CASCADE,

			device_id UUID NOT NULL
				REFERENCES devices(id)
				ON DELETE CASCADE,

			metric_key VARCHAR(100) NOT NULL,

			value_number DOUBLE PRECISION,

			value_text TEXT,

			value_boolean BOOLEAN,

			quality VARCHAR(30),

			message_id VARCHAR(100),

			metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

			CONSTRAINT telemetry_single_value CHECK (
				num_nonnulls(
					value_number,
					value_text,
					value_boolean
				) = 1
			)
		);

		-- Older Nephos databases may have been created before the telemetry
		-- device relationship used ON DELETE CASCADE. Reconcile the existing
		-- constraint and remove measurements whose device no longer exists.
		DO $block$
		DECLARE
			device_constraint TEXT;
		BEGIN
			SELECT key_usage.constraint_name
			INTO device_constraint
			FROM information_schema.key_column_usage AS key_usage
			JOIN information_schema.referential_constraints AS reference
				ON reference.constraint_schema = key_usage.constraint_schema
				AND reference.constraint_name = key_usage.constraint_name
			WHERE key_usage.table_schema = 'public'
				AND key_usage.table_name = 'telemetry'
				AND key_usage.column_name = 'device_id'
				AND reference.delete_rule <> 'CASCADE'
			LIMIT 1;

			IF device_constraint IS NOT NULL THEN
				EXECUTE format('ALTER TABLE telemetry DROP CONSTRAINT %I', device_constraint);
			END IF;
		END
		$block$;

		DELETE FROM telemetry AS measurement
		WHERE NOT EXISTS (
			SELECT 1 FROM devices WHERE devices.id = measurement.device_id
		);


		DO $block$
		BEGIN
			IF NOT EXISTS (
				SELECT 1
				FROM information_schema.key_column_usage
				WHERE table_schema = 'public'
					AND table_name = 'telemetry'
					AND column_name = 'device_id'
					AND position_in_unique_constraint IS NOT NULL
			) THEN
				ALTER TABLE telemetry
					ADD CONSTRAINT telemetry_device_id_fkey
					FOREIGN KEY (device_id)
					REFERENCES devices(id)
					ON DELETE CASCADE;
			END IF;
		END
		$block$;

		DO $block$
		BEGIN
			IF EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'create_hypertable') THEN
				EXECUTE 'SELECT create_hypertable(''telemetry'', ''time'', if_not_exists => TRUE)';
			END IF;
		END
		$block$;

		CREATE INDEX IF NOT EXISTS idx_telemetry_device_time
			ON telemetry(device_id, time DESC);

		CREATE INDEX IF NOT EXISTS idx_telemetry_org_time
			ON telemetry(organization_id, time DESC);

		CREATE INDEX IF NOT EXISTS idx_telemetry_metric_time
			ON telemetry(
				organization_id,
				device_id,
				metric_key,
				time DESC
			);
		`,
	)

	return err
}
