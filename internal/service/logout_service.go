package service

import (
	"auth/internal/dto"
	"context"
)

type LogoutServiceInterface interface {
	Execute(ctx context.Context, userID string, req *dto.LogoutRequest, revokeAll bool) error
}
