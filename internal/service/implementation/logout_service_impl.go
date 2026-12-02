package implementation

import (
	"auth/internal/dto"
	"auth/internal/repository"
	"auth/internal/utils"
	"context"
)

type LogoutServiceImpl struct {
	refreshTokenRepository repository.RefreshTokenRepository
}

func NewLogoutService(refreshTokenRepository repository.RefreshTokenRepository) *LogoutServiceImpl {
	return &LogoutServiceImpl{refreshTokenRepository: refreshTokenRepository}
}

func (s *LogoutServiceImpl) Execute(ctx context.Context, userID string, req *dto.LogoutRequest, revokeAll bool) error {
	if revokeAll {
		return s.refreshTokenRepository.RevokeAllRefreshTokensForUser(ctx, userID)
	}

	tokenHash := utils.HashRefreshToken(req.RefreshToken)

	stored, err := s.refreshTokenRepository.GetByToken(ctx, tokenHash)
	if err != nil {
		return nil
	}

	if stored.UserID.String() != userID {
		return nil
	}

	_ = s.refreshTokenRepository.RevokeRefreshToken(ctx, tokenHash)
	return nil
}
