package implementation

import (
	"auth/internal/errors"
	"auth/internal/model"
	"context"
	stdErrors "errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EmailChangeTokenRepositoryImpl struct {
	db *pgxpool.Pool
}

func NewEmailChangeTokenRepository(db *pgxpool.Pool) *EmailChangeTokenRepositoryImpl {
	return &EmailChangeTokenRepositoryImpl{db: db}
}

func (r *EmailChangeTokenRepositoryImpl) Create(ctx context.Context, userID uuid.UUID, newEmail, tokenHash string) (*model.EmailChangeToken, error) {
	t := model.EmailChangeToken{
		ID:        uuid.New(),
		UserID:    userID,
		NewEmail:  newEmail,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(30 * time.Minute),
		Used:      false,
	}
	query := `INSERT INTO public.email_change_token (id, user_id, new_email, token_hash, expires_at, used)
	          VALUES ($1, $2, $3, $4, $5, $6) RETURNING created_at`
	err := r.db.QueryRow(ctx, query, t.ID, t.UserID, t.NewEmail, t.TokenHash, t.ExpiresAt, t.Used).Scan(&t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *EmailChangeTokenRepositoryImpl) FindByTokenHash(ctx context.Context, tokenHash string) (*model.EmailChangeToken, error) {
	var t model.EmailChangeToken
	query := `SELECT id, user_id, new_email, token_hash, expires_at, used, created_at
	          FROM public.email_change_token WHERE token_hash = $1`
	err := r.db.QueryRow(ctx, query, tokenHash).Scan(
		&t.ID, &t.UserID, &t.NewEmail, &t.TokenHash, &t.ExpiresAt, &t.Used, &t.CreatedAt,
	)
	if err != nil {
		if stdErrors.Is(err, pgx.ErrNoRows) {
			return nil, errors.ErrorInvalidOrExpiredToken
		}
		return nil, err
	}
	return &t, nil
}

func (r *EmailChangeTokenRepositoryImpl) MarkUsedAndInvalidateOthers(ctx context.Context, tokenID, userID uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx,
		`UPDATE public.email_change_token SET used = TRUE WHERE id = $1`, tokenID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx,
		`UPDATE public.email_change_token SET used = TRUE WHERE user_id = $1 AND id != $2 AND used = FALSE`,
		userID, tokenID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *EmailChangeTokenRepositoryImpl) ConfirmEmailChange(ctx context.Context, tokenID, userID uuid.UUID, newEmail string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	_, err = tx.Exec(ctx,
		`UPDATE public."user" SET email = $1, updated_at = now() WHERE id = $2`,
		newEmail, userID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx,
		`UPDATE public.email_change_token SET used = TRUE WHERE id = $1`, tokenID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx,
		`UPDATE public.email_change_token SET used = TRUE WHERE user_id = $1 AND id != $2 AND used = FALSE`,
		userID, tokenID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}
