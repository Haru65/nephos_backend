package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repository *Repository
}

func (s *Service) Register(
	ctx context.Context,
	organizationName string,
	name string,
	email string,
	password string,
) (string, error) {
	if strings.TrimSpace(organizationName) == "" || strings.TrimSpace(name) == "" {
		return "", errors.New("organization and name are required")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return "", errors.New("a valid email is required")
	}
	if len(password) < 8 {
		return "", errors.New("password must have at least 8 characters")
	}
	passwordHash, err := PassHash(password)
	if err != nil {
		return "", err
	}
	user, err := s.repository.CreateOrganizationUser(ctx, organizationName, name, email, passwordHash)
	if err != nil {
		return "", err
	}
	return GenerateToken(user)
}

func (s *Service) User(ctx context.Context, id string) (*User, error) {
	return s.repository.FindUserByID(ctx, id)
}

func NewService(repository *Repository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error) {
	user, err := s.repository.FindUserByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if user.Status != "ACTIVE" {
		return "", errors.New("user is inactive")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	token, err := GenerateToken(user)
	if err != nil {
		return "", err
	}

	return token, nil
}
