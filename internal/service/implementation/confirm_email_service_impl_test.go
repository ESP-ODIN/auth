package implementation

import (
	"auth/internal/dto"
	appErrors "auth/internal/errors"
	"auth/internal/model"
	"auth/internal/utils"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newConfirmEmailService() (*ConfirmEmailService, *MockEmailChangeTokenRepo, *MockUserRepo, *MockRefreshTokenRepo) {
	emailChangeRepo := new(MockEmailChangeTokenRepo)
	userRepo := new(MockUserRepo)
	refreshRepo := new(MockRefreshTokenRepo)
	svc := NewConfirmEmailService(emailChangeRepo, userRepo, refreshRepo)
	svc.now = func() time.Time { return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC) }
	return svc, emailChangeRepo, userRepo, refreshRepo
}

func TestConfirmEmail_Success(t *testing.T) {
	svc, emailChangeRepo, userRepo, refreshRepo := newConfirmEmailService()

	tokenID := uuid.New()
	userID := uuid.New()
	rawToken := "my-raw-token"
	hash := utils.SHA256Hash(rawToken)

	token := &model.EmailChangeToken{
		ID:        tokenID,
		UserID:    userID,
		NewEmail:  "new@example.com",
		TokenHash: hash,
		ExpiresAt: time.Date(2026, 1, 1, 13, 0, 0, 0, time.UTC),
		Used:      false,
	}

	emailChangeRepo.On("FindByTokenHash", mock.Anything, hash).Return(token, nil)
	userRepo.On("ExistsByEmail", mock.Anything, "new@example.com").Return(false, nil)
	emailChangeRepo.On("ConfirmEmailChange", mock.Anything, tokenID, userID, "new@example.com").Return(nil)
	refreshRepo.On("RevokeAllRefreshTokensForUser", mock.Anything, userID.String()).Return(nil)

	err := svc.Execute(context.Background(), &dto.ConfirmEmailRequest{Token: rawToken})

	assert.NoError(t, err)
	emailChangeRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
	refreshRepo.AssertExpectations(t)
}

func TestConfirmEmail_TokenNotFound(t *testing.T) {
	svc, emailChangeRepo, _, _ := newConfirmEmailService()

	emailChangeRepo.On("FindByTokenHash", mock.Anything, mock.AnythingOfType("string")).Return(nil, appErrors.ErrorInvalidOrExpiredToken)

	err := svc.Execute(context.Background(), &dto.ConfirmEmailRequest{Token: "unknown"})

	assert.ErrorIs(t, err, appErrors.ErrorInvalidOrExpiredToken)
}

func TestConfirmEmail_TokenAlreadyUsed(t *testing.T) {
	svc, emailChangeRepo, _, _ := newConfirmEmailService()

	token := &model.EmailChangeToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		NewEmail:  "new@example.com",
		ExpiresAt: time.Date(2026, 1, 1, 13, 0, 0, 0, time.UTC),
		Used:      true,
	}
	emailChangeRepo.On("FindByTokenHash", mock.Anything, mock.AnythingOfType("string")).Return(token, nil)

	err := svc.Execute(context.Background(), &dto.ConfirmEmailRequest{Token: "used-token"})

	assert.ErrorIs(t, err, appErrors.ErrorInvalidOrExpiredToken)
}

func TestConfirmEmail_TokenExpired(t *testing.T) {
	svc, emailChangeRepo, _, _ := newConfirmEmailService()

	token := &model.EmailChangeToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		NewEmail:  "new@example.com",
		ExpiresAt: time.Date(2026, 1, 1, 11, 0, 0, 0, time.UTC),
		Used:      false,
	}
	emailChangeRepo.On("FindByTokenHash", mock.Anything, mock.AnythingOfType("string")).Return(token, nil)

	err := svc.Execute(context.Background(), &dto.ConfirmEmailRequest{Token: "expired-token"})

	assert.ErrorIs(t, err, appErrors.ErrorInvalidOrExpiredToken)
}

func TestConfirmEmail_EmailAlreadyTaken(t *testing.T) {
	svc, emailChangeRepo, userRepo, _ := newConfirmEmailService()

	token := &model.EmailChangeToken{
		ID:        uuid.New(),
		UserID:    uuid.New(),
		NewEmail:  "taken@example.com",
		ExpiresAt: time.Date(2026, 1, 1, 13, 0, 0, 0, time.UTC),
		Used:      false,
	}
	emailChangeRepo.On("FindByTokenHash", mock.Anything, mock.AnythingOfType("string")).Return(token, nil)
	userRepo.On("ExistsByEmail", mock.Anything, "taken@example.com").Return(true, nil)

	err := svc.Execute(context.Background(), &dto.ConfirmEmailRequest{Token: "some-token"})

	assert.ErrorIs(t, err, appErrors.ErrorEmailAlreadyExists)
}

func TestConfirmEmail_ConfirmEmailChangeFails(t *testing.T) {
	svc, emailChangeRepo, userRepo, _ := newConfirmEmailService()

	tokenID := uuid.New()
	userID := uuid.New()
	token := &model.EmailChangeToken{
		ID:        tokenID,
		UserID:    userID,
		NewEmail:  "new@example.com",
		ExpiresAt: time.Date(2026, 1, 1, 13, 0, 0, 0, time.UTC),
		Used:      false,
	}

	emailChangeRepo.On("FindByTokenHash", mock.Anything, mock.AnythingOfType("string")).Return(token, nil)
	userRepo.On("ExistsByEmail", mock.Anything, "new@example.com").Return(false, nil)

	dbErr := errors.New("database unavailable")
	emailChangeRepo.On("ConfirmEmailChange", mock.Anything, tokenID, userID, "new@example.com").Return(dbErr)

	err := svc.Execute(context.Background(), &dto.ConfirmEmailRequest{Token: "some-token"})

	assert.ErrorIs(t, err, dbErr)
}

func TestConfirmEmail_RevokeTokensFails(t *testing.T) {
	svc, emailChangeRepo, userRepo, refreshRepo := newConfirmEmailService()

	tokenID := uuid.New()
	userID := uuid.New()
	token := &model.EmailChangeToken{
		ID:        tokenID,
		UserID:    userID,
		NewEmail:  "new@example.com",
		ExpiresAt: time.Date(2026, 1, 1, 13, 0, 0, 0, time.UTC),
		Used:      false,
	}

	emailChangeRepo.On("FindByTokenHash", mock.Anything, mock.AnythingOfType("string")).Return(token, nil)
	userRepo.On("ExistsByEmail", mock.Anything, "new@example.com").Return(false, nil)
	emailChangeRepo.On("ConfirmEmailChange", mock.Anything, tokenID, userID, "new@example.com").Return(nil)

	dbErr := errors.New("database unavailable")
	refreshRepo.On("RevokeAllRefreshTokensForUser", mock.Anything, userID.String()).Return(dbErr)

	err := svc.Execute(context.Background(), &dto.ConfirmEmailRequest{Token: "some-token"})

	assert.ErrorIs(t, err, dbErr)
}
