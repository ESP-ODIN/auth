package implementation

import (
	"auth/internal/dto"
	"auth/internal/errors"
	"auth/internal/repository"
	"auth/internal/service"
	"auth/internal/utils"
	"context"
	"fmt"

	"github.com/google/uuid"
)

type DeleteAccountService struct {
	userRepo       repository.UserRepository
	internalClient service.InternalClient
}

func NewDeleteAccountService(
	userRepo repository.UserRepository,
	internalClient service.InternalClient,
) *DeleteAccountService {
	return &DeleteAccountService{
		userRepo:       userRepo,
		internalClient: internalClient,
	}
}

func (s *DeleteAccountService) Execute(ctx context.Context, userID string, req *dto.DeleteAccountRequest) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if !utils.ComparePassword(user.Password, req.Password) {
		return errors.ErrorInvalidCredentials
	}

	if err := s.internalClient.NotifyMarketplaceAccountDeleted(ctx, userID, req.DeleteAgents); err != nil {
		return fmt.Errorf("%w: marketplace: %v", errors.ErrorBadGateway, err)
	}

	if err := s.internalClient.NotifySocialAccountDeleted(ctx, userID); err != nil {
		return fmt.Errorf("%w: social: %v", errors.ErrorBadGateway, err)
	}

	uid, _ := uuid.Parse(userID)
	if err := s.userRepo.Delete(ctx, uid); err != nil {
		return err
	}

	return nil
}
