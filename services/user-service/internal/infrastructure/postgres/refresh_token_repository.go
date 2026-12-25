package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/employee-portal/user-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenRepository struct{ pool *pgxpool.Pool }

var _ domain.RefreshTokenRepository = (*RefreshTokenRepository)(nil)

func NewRefreshTokenRepository(pool *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{pool: pool}
}

const insertToken = `INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, created_at) VALUES ($1,$2,$3,$4,$5)`

func (r *RefreshTokenRepository) Create(ctx context.Context, t domain.RefreshToken) error {
	_, err := r.pool.Exec(ctx, insertToken, t.ID, t.UserID, t.TokenHash, t.ExpiresAt, t.CreatedAt)
	return err
}

func (r *RefreshTokenRepository) Rotate(ctx context.Context, oldHash string, now time.Time, next domain.RefreshToken) (string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var userID string
	var expiresAt time.Time
	var revokedAt *time.Time
	err = tx.QueryRow(ctx, `SELECT user_id::text, expires_at, revoked_at FROM refresh_tokens
	  WHERE token_hash = $1 FOR UPDATE`, oldHash).Scan(&userID, &expiresAt, &revokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrInvalidRefreshToken
	}
	if err != nil {
		return "", err
	}

	if revokedAt != nil {
		// Replay of a used token: assume it leaked and end every session of this user.
		_ = tx.Rollback(ctx)
		_, _ = r.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = $2 WHERE user_id = $1 AND revoked_at IS NULL`, userID, now)
		return "", domain.ErrInvalidRefreshToken
	}
	if !expiresAt.After(now) {
		return "", domain.ErrInvalidRefreshToken
	}

	if _, err := tx.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = $2 WHERE token_hash = $1`, oldHash, now); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, insertToken, next.ID, userID, next.TokenHash, next.ExpiresAt, next.CreatedAt); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return userID, nil
}

func (r *RefreshTokenRepository) Revoke(ctx context.Context, hash string, now time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = $2 WHERE token_hash = $1 AND revoked_at IS NULL`, hash, now)
	return err
}

func (r *RefreshTokenRepository) DeleteOthers(ctx context.Context, userID, keepHash string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM refresh_tokens
	  WHERE user_id = $1 AND token_hash <> $2 AND revoked_at IS NULL`, userID, keepHash)
	return err
}
