package implementation

import (
	"auth/internal/dto"
	"auth/internal/errors"
	"auth/internal/repository"
	"auth/internal/service"
	"auth/internal/utils"
	"context"
	"log"
	"strings"
)

type ChangeEmailService struct {
	userRepo           repository.UserRepository
	emailChangeRepo    repository.EmailChangeTokenRepository
	email              service.EmailSender
}

func NewChangeEmailService(
	userRepo repository.UserRepository,
	emailChangeRepo repository.EmailChangeTokenRepository,
	email service.EmailSender,
) *ChangeEmailService {
	return &ChangeEmailService{
		userRepo:        userRepo,
		emailChangeRepo: emailChangeRepo,
		email:           email,
	}
}

func (s *ChangeEmailService) Execute(ctx context.Context, userID string, req *dto.ChangeEmailRequest) error {
	user, err := s.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if !utils.ComparePassword(user.Password, req.Password) {
		return errors.ErrorInvalidCredentials
	}

	newEmail := strings.ToLower(strings.TrimSpace(req.NewEmail))

	exists, err := s.userRepo.ExistsByEmail(ctx, newEmail)
	if err != nil {
		return err
	}
	if exists {
		return errors.ErrorEmailAlreadyExists
	}

	rawToken, err := generateSecureToken(32)
	if err != nil {
		return err
	}

	hash := utils.SHA256Hash(rawToken)

	if _, err := s.emailChangeRepo.Create(ctx, user.ID, newEmail, hash); err != nil {
		return err
	}

	if err := s.email.SendEmailChangeConfirmation(newEmail, rawToken); err != nil {
		log.Printf("change-email: send confirmation: %v", err)
	}

	return nil
}
