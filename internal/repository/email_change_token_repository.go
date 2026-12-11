package repository

import (
	"auth/internal/model"
	"context"

	"github.com/google/uuid"
)

type EmailChangeTokenRepository interface {
	Create(ctx context.Context, userID uuid.UUID, newEmail, tokenHash string) (*model.EmailChangeToken, error)
	FindByTokenHash(ctx context.Context, tokenHash string) (*model.EmailChangeToken, error)
	MarkUsedAndInvalidateOthers(ctx context.Context, tokenID, userID uuid.UUID) error
	ConfirmEmailChange(ctx context.Context, tokenID, userID uuid.UUID, newEmail string) error
}
