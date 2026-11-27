package auth

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID             string
	OrganizationID string
	Name           string
	Email          string
	PasswordHash   string
	Role           string
	Status         string
}

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{
		pool: pool,
	}
}

func (r *Repository) FindUserByEmail(
	ctx context.Context,
	email string,
) (*User, error) {
	var user User

	err := r.pool.QueryRow(
		ctx,
		`
		SELECT
			id,
			organization_id,
			name,
			email,
			password_hash,
			role,
			status
		FROM users
		WHERE email = $1
		`,
		strings.ToLower(strings.TrimSpace(email)),
	).Scan(
		&user.ID,
		&user.OrganizationID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.Status,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *Repository) CreateOrganizationUser(
	ctx context.Context,
	organizationName string,
	name string,
	email string,
	passwordHash string,
) (*User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var organizationID string
	err = tx.QueryRow(ctx, `
		INSERT INTO organizations (name, organization_type)
		VALUES ($1, 'CUSTOMER')
		RETURNING id
	`, strings.TrimSpace(organizationName)).Scan(&organizationID)
	if err != nil {
		return nil, err
	}

	user := &User{}
	err = tx.QueryRow(ctx, `
		INSERT INTO users (organization_id, name, email, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id, organization_id, name, email, password_hash, role, status
	`, organizationID, strings.TrimSpace(name), strings.ToLower(strings.TrimSpace(email)), passwordHash).Scan(
		&user.ID,
		&user.OrganizationID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.Status,
	)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return user, nil
}

func (r *Repository) FindUserByID(ctx context.Context, id string) (*User, error) {
	var user User
	err := r.pool.QueryRow(ctx, `
		SELECT id, organization_id, name, email, password_hash, role, status
		FROM users
		WHERE id = $1
	`, id).Scan(
		&user.ID,
		&user.OrganizationID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.Status,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
