package service

import (
	"auth/internal/dto"
	"context"
)

type ChangeEmailServiceInterface interface {
	Execute(ctx context.Context, userID string, req *dto.ChangeEmailRequest) error
}
