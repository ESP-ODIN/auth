package service

import (
	"auth/internal/dto"
	"context"
)

type DeleteAccountServiceInterface interface {
	Execute(ctx context.Context, userID string, req *dto.DeleteAccountRequest) error
}
