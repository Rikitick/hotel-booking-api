package service

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Rikitick/hotel-booking-api/internal/model"
	"github.com/Rikitick/hotel-booking-api/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func hashUserPassword(password string) (string, error) {
	const iterations = 600000
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2-sha256$%d$%x$%x", iterations, salt, key), nil
}

func userChanges(in model.UserInput, create bool) (repository.UserChanges, error) {
	var u repository.UserChanges
	if create && (in.FirstName == nil || in.LastName == nil || in.Email == nil || in.Password == nil) {
		return u, ErrInvalidInput
	}
	if in == (model.UserInput{}) {
		return u, ErrInvalidInput
	}
	for _, name := range []*string{in.FirstName, in.LastName} {
		if name != nil && (strings.TrimSpace(*name) == "" || strings.ContainsRune(*name, 0) || utf8.RuneCountInString(*name) > 100) {
			return u, ErrInvalidInput
		}
	}
	if in.Email != nil {
		addr, err := mail.ParseAddress(*in.Email)
		if err != nil || addr.Address != *in.Email || utf8.RuneCountInString(*in.Email) > 255 {
			return u, ErrInvalidInput
		}
	}
	if in.Password != nil {
		if strings.TrimSpace(*in.Password) == "" {
			return u, ErrInvalidInput
		}
		hash, err := hashUserPassword(*in.Password)
		if err != nil {
			return u, err
		}
		u.PasswordHash = &hash
	}
	u.FirstName, u.LastName, u.Email = in.FirstName, in.LastName, in.Email
	return u, nil
}

func userError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
		return ErrInvalidInput
	}
	return err
}

func (s *UserService) Create(ctx context.Context, in model.UserInput) (*model.User, error) {
	changes, err := userChanges(in, true)
	if err != nil {
		return nil, err
	}
	u, err := s.repo.Create(ctx, changes)
	return u, userError(err)
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*model.User, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}
	u, err := s.repo.GetByID(ctx, id)
	return u, userError(err)
}

func (s *UserService) GetAll(ctx context.Context) ([]model.User, error) {
	return s.repo.GetAll(ctx)
}

func (s *UserService) Update(ctx context.Context, id int64, in model.UserInput) (*model.User, error) {
	if id <= 0 {
		return nil, ErrInvalidInput
	}
	changes, err := userChanges(in, false)
	if err != nil {
		return nil, err
	}
	u, err := s.repo.Update(ctx, id, changes)
	return u, userError(err)
}

func (s *UserService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidInput
	}
	return userError(s.repo.Delete(ctx, id))
}
