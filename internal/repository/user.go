package repository

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Rikitick/hotel-booking-api/internal/model"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

type UserChanges struct {
	FirstName, LastName, Email, PasswordHash *string
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

const userColumns = "id, first_name, last_name, email, role, created_at"

func scanUser(row pgx.Row) (*model.User, error) {
	var u model.User
	err := row.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Role, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Create(ctx context.Context, u UserChanges) (*model.User, error) {
	const query = `INSERT INTO users (first_name, last_name, email, password_hash)
		VALUES ($1, $2, $3, $4) RETURNING ` + userColumns
	return scanUser(r.pool.QueryRow(ctx, query, u.FirstName, u.LastName, u.Email, u.PasswordHash))
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	const query = "SELECT " + userColumns + " FROM users WHERE id = $1"
	return scanUser(r.pool.QueryRow(ctx, query, id))
}

func (r *UserRepository) GetAll(ctx context.Context) ([]model.User, error) {
	rows, err := r.pool.Query(ctx, "SELECT "+userColumns+" FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]model.User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, rows.Err()
}

func (r *UserRepository) Update(ctx context.Context, id int64, u UserChanges) (*model.User, error) {
	const query = `UPDATE users SET
		first_name = COALESCE($1, first_name),
		last_name = COALESCE($2, last_name),
		email = COALESCE($3, email),
		password_hash = COALESCE($4, password_hash)
		WHERE id = $5 RETURNING ` + userColumns
	return scanUser(r.pool.QueryRow(ctx, query, u.FirstName, u.LastName, u.Email, u.PasswordHash, id))
}

func (r *UserRepository) Delete(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM users WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
