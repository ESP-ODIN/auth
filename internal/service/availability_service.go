package service

import (
	"auth/internal/dto"
	"context"
)

type AvailabilityServiceInterface interface {
	Check(ctx context.Context, email, username string) (*dto.AvailabilityResponse, error)
}
