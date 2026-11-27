package model

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateUserschema(pool *pgxpool.Pool) error {
	_, err := pool.Exec(
		context.Background(),
		`
		CREATE TABLE IF NOT EXISTS organizations (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

			name VARCHAR(150) NOT NULL,

			organization_type VARCHAR(30) NOT NULL
				CHECK (organization_type IN (
					'PLATFORM',
					'PARTNER',
					'CUSTOMER'
				)),

			parent_organization_id UUID
				REFERENCES organizations(id)
				ON DELETE RESTRICT,

			status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',

			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS tenants (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

			name VARCHAR(150) NOT NULL,

			organization_type VARCHAR(30) NOT NULL,

			parent_organization_id UUID
				REFERENCES organizations(id),

			status VARCHAR(30) DEFAULT 'ACTIVE',

			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		);
		CREATE TABLE IF NOT EXISTS users (
    		id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    		organization_id UUID NOT NULL
        	REFERENCES organizations(id)
		ON DELETE RESTRICT,

		name VARCHAR(150) NOT NULL,

		email VARCHAR(255) UNIQUE NOT NULL,

		password_hash TEXT NOT NULL,

		role VARCHAR(30) NOT NULL DEFAULT 'USER'
			CHECK (role IN ('ADMIN', 'USER')),

	    	status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',

    		 created_at TIMESTAMPTZ DEFAULT NOW(),
  		  updated_at TIMESTAMPTZ DEFAULT NOW()
);

		ALTER TABLE users
			ADD COLUMN IF NOT EXISTS role VARCHAR(30) NOT NULL DEFAULT 'USER';

		-- Reconcile older installations whose role constraint predates the
		-- platform-owner role.
		ALTER TABLE users DROP CONSTRAINT IF EXISTS users_role_check;
		ALTER TABLE users ADD CONSTRAINT users_role_check
			CHECK (role IN ('SUPER_ADMIN', 'ADMIN', 'USER'));



		`,
	)

	return err
}
