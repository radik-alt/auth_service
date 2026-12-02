package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/radik-alt/auth_service/user/internal/model"
	"github.com/radik-alt/auth_service/user/internal/repository"
)

const uniqueViolationCode = "23505"

var uniqueIndexErrors = map[string]error{
	"users_email_uniq":    repository.ErrEmailTaken,
	"users_username_uniq": repository.ErrUsernameTaken,
	"users_phone_uniq":    repository.ErrPhoneTaken,
}

const userColumns = `id, email, username, phone, has_avatar, bio, password_hash,
	status, email_verified, created_at, updated_at, deleted_at`

type userRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) repository.UserRepository {
	return &userRepo{pool: pool}
}

func (r *userRepo) CreateUser(ctx context.Context, param model.CreateUserParams) (*model.User, error) {
	query := `
		INSERT INTO users (email, username, phone, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING ` + userColumns

	user, err := scanUser(r.pool.QueryRow(ctx, query, param.Email, param.Username, param.Phone, param.PasswordHash))
	if err != nil {
		if mapped := mapUniqueViolation(err); mapped != nil {
			return nil, mapped
		}
		return nil, fmt.Errorf("insert user: %w", err)
	}

	return user, nil
}

func (r *userRepo) UpdateUser(ctx context.Context, userID string, params model.UpdateUserParams) (*model.User, error) {
	query := `
		UPDATE users
		SET username = COALESCE($1, username),
		    phone = CASE WHEN $2::text IS NULL THEN phone ELSE NULLIF($2::text, '') END,
		    bio = COALESCE($3, bio),
		    updated_at = now()
		WHERE id = $4 AND deleted_at IS NULL
		RETURNING ` + userColumns

	user, err := scanUser(r.pool.QueryRow(ctx, query, params.Username, params.Phone, params.Bio, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		if mapped := mapUniqueViolation(err); mapped != nil {
			return nil, mapped
		}

		return nil, fmt.Errorf("update user: %w", err)
	}

	return user, nil
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `
		SELECT ` + userColumns + `
		FROM users
		WHERE email = $1 AND deleted_at IS NULL`

	user, err := scanUser(r.pool.QueryRow(ctx, query, email))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}

		return nil, fmt.Errorf("get user by email: %w", err)
	}

	return user, nil
}

func (r *userRepo) GetByUserId(ctx context.Context, userId string) (*model.User, error) {
	query := `
		SELECT ` + userColumns + `
		FROM users
		WHERE id = $1 AND deleted_at IS NULL`

	user, err := scanUser(r.pool.QueryRow(ctx, query, userId))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}

		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}

func (r *userRepo) SetHasAvatar(ctx context.Context, userID string, hasAvatar bool) (*model.User, error) {
	query := `
		UPDATE users
		SET has_avatar = $1,
		    updated_at = now()
		WHERE id = $2 AND deleted_at IS NULL
		RETURNING ` + userColumns

	user, err := scanUser(r.pool.QueryRow(ctx, query, hasAvatar, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("set has_avatar: %w", err)
	}

	return user, nil
}

// scanUser читает одного пользователя; порядок полей строго как в userColumns
func scanUser(row pgx.Row) (*model.User, error) {
	var u model.User
	err := row.Scan(
		&u.ID, &u.Email, &u.Username, &u.Phone, &u.HasAvatar, &u.Bio, &u.PasswordHash,
		&u.Status, &u.EmailVerified, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func mapUniqueViolation(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != uniqueViolationCode {
		return nil
	}
	return uniqueIndexErrors[pgErr.ConstraintName]
}
