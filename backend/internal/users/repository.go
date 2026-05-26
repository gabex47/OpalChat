package users

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

type rowScanner interface {
	Scan(dest ...any) error
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByID(ctx context.Context, id string) (User, error) {
	return scanUser(r.db.QueryRow(ctx, `
SELECT id, username, email, display_name, avatar_url, bio, created_at
FROM users
WHERE id = $1
`, id))
}

func (r *Repository) FindByUsername(ctx context.Context, value string) (User, error) {
	username, err := NormalizeUsername(value)
	if err != nil {
		return User{}, err
	}

	return scanUser(r.db.QueryRow(ctx, `
SELECT id, username, email, display_name, avatar_url, bio, created_at
FROM users
WHERE username = $1
`, username))
}

func (r *Repository) Search(ctx context.Context, query string, currentUserID string) ([]User, error) {
	normalized := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(query)), "@")
	if normalized == "" {
		return []User{}, nil
	}

	rows, err := r.db.Query(ctx, `
SELECT id, username, email, display_name, avatar_url, bio, created_at
FROM users
WHERE username ILIKE $1 AND id <> $2
ORDER BY username
LIMIT 20
`, normalized+"%", currentUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make([]User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, user)
	}

	return results, rows.Err()
}

func (r *Repository) UsernameAvailable(ctx context.Context, value string) (bool, string, error) {
	username, err := NormalizeUsername(value)
	if err != nil {
		return false, "", err
	}

	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`, username).Scan(&exists); err != nil {
		return false, "", err
	}

	return !exists, username, nil
}

type ProfileUpdate struct {
	DisplayName *string
	Bio         *string
	AvatarURL   *string
}

func (r *Repository) UpdateProfile(ctx context.Context, userID string, input ProfileUpdate) (User, error) {
	return scanUser(r.db.QueryRow(ctx, `
UPDATE users
SET
	display_name = COALESCE($2, display_name),
	bio = COALESCE($3, bio),
	avatar_url = COALESCE($4, avatar_url)
WHERE id = $1
RETURNING id, username, email, display_name, avatar_url, bio, created_at
`, userID, nullableString(input.DisplayName), nullableString(input.Bio), nullableString(input.AvatarURL)))
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func scanUser(row rowScanner) (User, error) {
	var user User
	var email sql.NullString

	err := row.Scan(
		&user.ID,
		&user.Username,
		&email,
		&user.DisplayName,
		&user.AvatarURL,
		&user.Bio,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return User{}, pgx.ErrNoRows
		}
		return User{}, err
	}

	if email.Valid {
		value := email.String
		user.Email = &value
	}

	return user, nil
}
