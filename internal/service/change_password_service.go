package service

import (
	"auth/internal/dto"
	"context"
)

type ChangePasswordServiceInterface interface {
	Execute(ctx context.Context, userID string, req *dto.ChangePasswordRequest) error
}
