package auth

import (
	"context"
	"fmt"
	"net/mail"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BootstrapAdmin creates or updates the local admin account from environment
// variables. It is safe to run every time the application starts.
func BootstrapAdmin(ctx context.Context, pool *pgxpool.Pool) error {
	organizationName := strings.TrimSpace(os.Getenv("ADMIN_ORGANIZATION"))
	name := strings.TrimSpace(os.Getenv("ADMIN_NAME"))
	email := strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_EMAIL")))
	password := os.Getenv("ADMIN_PASSWORD")

	// Admin bootstrapping is optional when no admin variables are provided.
	if organizationName == "" && name == "" && email == "" && password == "" {
		return nil
	}
	if organizationName == "" || name == "" || email == "" || password == "" {
		return fmt.Errorf("ADMIN_ORGANIZATION, ADMIN_NAME, ADMIN_EMAIL and ADMIN_PASSWORD must all be set")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return fmt.Errorf("ADMIN_EMAIL must be a valid email address")
	}
	if len(password) < 12 {
		return fmt.Errorf("ADMIN_PASSWORD must have at least 12 characters")
	}

	passwordHash, err := PassHash(password)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	transaction, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("start admin bootstrap: %w", err)
	}
	defer transaction.Rollback(ctx)

	var organizationID string
	err = transaction.QueryRow(ctx, `
		SELECT id
		FROM organizations
		WHERE name = $1 AND organization_type = 'PLATFORM'
		LIMIT 1
	`, organizationName).Scan(&organizationID)
	if err == pgx.ErrNoRows {
		err = transaction.QueryRow(ctx, `
			INSERT INTO organizations (name, organization_type)
			VALUES ($1, 'PLATFORM')
			RETURNING id
		`, organizationName).Scan(&organizationID)
	}
	if err != nil {
		return fmt.Errorf("ensure admin organization: %w", err)
	}

	_, err = transaction.Exec(ctx, `
		INSERT INTO users (
			organization_id, name, email, password_hash, role, status
		)
		VALUES ($1, $2, $3, $4, 'SUPER_ADMIN', 'ACTIVE')
		ON CONFLICT (email) DO UPDATE SET
			organization_id = EXCLUDED.organization_id,
			name = EXCLUDED.name,
			password_hash = EXCLUDED.password_hash,
			role = 'SUPER_ADMIN',
			status = 'ACTIVE',
			updated_at = NOW()
	`, organizationID, name, email, passwordHash)
	if err != nil {
		return fmt.Errorf("ensure admin user: %w", err)
	}

	if err := transaction.Commit(ctx); err != nil {
		return fmt.Errorf("commit admin bootstrap: %w", err)
	}

	return nil
}
