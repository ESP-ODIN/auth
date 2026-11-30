package implementation

import (
	"auth/internal/dto"
	"auth/internal/errors"
	"auth/internal/repository"
	"auth/internal/utils"
	"context"
)

type ChangePasswordService struct {
	userRepo         repository.UserRepository
	refreshTokenRepo repository.RefreshTokenRepository
}

func NewChangePasswordService(
	userRepo repository.UserRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
) *ChangePasswordService {
	return &ChangePasswordService{
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
	}
}

func (s *ChangePasswordService) Execute(ctx context.Context, userID string, req *dto.ChangePasswordRequest) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if !utils.ComparePassword(user.Password, req.CurrentPassword) {
		return errors.ErrorInvalidCredentials
	}

	if utils.ComparePassword(user.Password, req.NewPassword) {
		return errors.ErrorSamePassword
	}

	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return err
	}

	if err := s.userRepo.UpdatePassword(ctx, user.ID, hashedPassword); err != nil {
		return err
	}

	if err := s.refreshTokenRepo.RevokeAllRefreshTokensForUser(ctx, userID); err != nil {
		return err
	}

	return nil
}
