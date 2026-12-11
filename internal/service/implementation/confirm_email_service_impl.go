package implementation

import (
	"auth/internal/dto"
	"auth/internal/errors"
	"auth/internal/repository"
	"auth/internal/utils"
	"context"
	"time"
)

type ConfirmEmailService struct {
	emailChangeRepo  repository.EmailChangeTokenRepository
	userRepo         repository.UserRepository
	refreshTokenRepo repository.RefreshTokenRepository
	now              func() time.Time
}

func NewConfirmEmailService(
	emailChangeRepo repository.EmailChangeTokenRepository,
	userRepo repository.UserRepository,
	refreshTokenRepo repository.RefreshTokenRepository,
) *ConfirmEmailService {
	return &ConfirmEmailService{
		emailChangeRepo:  emailChangeRepo,
		userRepo:         userRepo,
		refreshTokenRepo: refreshTokenRepo,
		now:              time.Now,
	}
}

func (s *ConfirmEmailService) Execute(ctx context.Context, req *dto.ConfirmEmailRequest) error {
	hash := utils.SHA256Hash(req.Token)

	token, err := s.emailChangeRepo.FindByTokenHash(ctx, hash)
	if err != nil {
		return errors.ErrorInvalidOrExpiredToken
	}

	if token.Used || token.ExpiresAt.Before(s.now()) {
		return errors.ErrorInvalidOrExpiredToken
	}

	exists, err := s.userRepo.ExistsByEmail(ctx, token.NewEmail)
	if err != nil {
		return err
	}
	if exists {
		return errors.ErrorEmailAlreadyExists
	}

	if err := s.emailChangeRepo.ConfirmEmailChange(ctx, token.ID, token.UserID, token.NewEmail); err != nil {
		return err
	}

	if err := s.refreshTokenRepo.RevokeAllRefreshTokensForUser(ctx, token.UserID.String()); err != nil {
		return err
	}

	return nil
}
