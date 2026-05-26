package auth

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/gabex47/OpalChat/backend/internal/users"
)

var (
	ErrBadCredentials = errors.New("invalid username or password")
	ErrConflict       = errors.New("username or email already exists")
	ErrUnauthorized   = errors.New("unauthorized")
)

type Service struct {
	db        *pgxpool.Pool
	jwtSecret []byte
}

type Claims struct {
	jwt.RegisteredClaims
}

type RegisterRequest struct {
	Username    string `json:"username"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string     `json:"token"`
	User  users.User `json:"user"`
}

func NewService(db *pgxpool.Pool, jwtSecret string) *Service {
	return &Service{
		db:        db,
		jwtSecret: []byte(jwtSecret),
	}
}

func (s *Service) Register(ctx context.Context, request RegisterRequest) (AuthResponse, error) {
	username, err := users.NormalizeUsername(request.Username)
	if err != nil {
		return AuthResponse{}, err
	}

	password := strings.TrimSpace(request.Password)
	if len(password) < 8 {
		return AuthResponse{}, errors.New("password must be at least 8 characters")
	}

	displayName := strings.TrimSpace(request.DisplayName)
	if displayName == "" {
		displayName = username
	}

	email := strings.TrimSpace(strings.ToLower(request.Email))
	var emailValue any
	if email != "" {
		emailValue = email
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResponse{}, err
	}

	userID := uuid.NewString()
	user, err := scanAuthUser(s.db.QueryRow(ctx, `
INSERT INTO users (id, username, email, password_hash, display_name)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, username, email, display_name, avatar_url, bio, created_at
`, userID, username, emailValue, string(passwordHash), displayName))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return AuthResponse{}, ErrConflict
		}
		return AuthResponse{}, err
	}

	token, err := s.createSession(ctx, user.ID)
	if err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{Token: token, User: user}, nil
}

func (s *Service) Login(ctx context.Context, request LoginRequest) (AuthResponse, error) {
	identifier := strings.TrimSpace(strings.ToLower(request.Username))
	username := strings.TrimPrefix(identifier, "@")
	email := ""
	if strings.Contains(identifier, "@") && !strings.HasPrefix(identifier, "@") {
		email = identifier
	}

	var passwordHash string
	user, err := scanAuthUserWithPassword(s.db.QueryRow(ctx, `
SELECT id, username, email, display_name, avatar_url, bio, created_at, password_hash
FROM users
WHERE username = $1 OR (email IS NOT NULL AND email = $2)
`, username, email), &passwordHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AuthResponse{}, ErrBadCredentials
		}
		return AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(request.Password)); err != nil {
		return AuthResponse{}, ErrBadCredentials
	}

	token, err := s.createSession(ctx, user.ID)
	if err != nil {
		return AuthResponse{}, err
	}

	return AuthResponse{Token: token, User: user}, nil
}

func (s *Service) Logout(ctx context.Context, sessionID string) error {
	_, err := s.db.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, sessionID)
	return err
}

func (s *Service) AuthenticateToken(ctx context.Context, rawToken string) (*Claims, error) {
	if strings.TrimSpace(rawToken) == "" {
		return nil, ErrUnauthorized
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(rawToken, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrUnauthorized
		}
		return s.jwtSecret, nil
	})
	if err != nil || token == nil || !token.Valid {
		return nil, ErrUnauthorized
	}

	var exists bool
	if err := s.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM sessions WHERE id = $1 AND user_id = $2 AND token = $3)`, claims.ID, claims.Subject, rawToken).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrUnauthorized
	}

	return claims, nil
}

func (s *Service) createSession(ctx context.Context, userID string) (string, error) {
	sessionID := uuid.NewString()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        sessionID,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(30 * 24 * time.Hour)),
		},
	}

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.jwtSecret)
	if err != nil {
		return "", err
	}

	if _, err := s.db.Exec(ctx, `INSERT INTO sessions (id, user_id, token) VALUES ($1, $2, $3)`, sessionID, userID, token); err != nil {
		return "", err
	}

	return token, nil
}

type authRowScanner interface {
	Scan(dest ...any) error
}

func scanAuthUser(row authRowScanner) (users.User, error) {
	var user users.User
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
		return users.User{}, err
	}

	if email.Valid {
		value := email.String
		user.Email = &value
	}

	return user, nil
}

func scanAuthUserWithPassword(row authRowScanner, passwordHash *string) (users.User, error) {
	var user users.User
	var email sql.NullString

	err := row.Scan(
		&user.ID,
		&user.Username,
		&email,
		&user.DisplayName,
		&user.AvatarURL,
		&user.Bio,
		&user.CreatedAt,
		passwordHash,
	)
	if err != nil {
		return users.User{}, err
	}

	if email.Valid {
		value := email.String
		user.Email = &value
	}

	return user, nil
}
