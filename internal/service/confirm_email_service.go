package service

import (
	"auth/internal/dto"
	"context"
)

type ConfirmEmailServiceInterface interface {
	Execute(ctx context.Context, req *dto.ConfirmEmailRequest) error
}
