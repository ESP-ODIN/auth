package implementation

import (
	"auth/internal/dto"
	appErrors "auth/internal/errors"
	"auth/internal/model"
	"auth/internal/utils"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newChangeEmailService() (*ChangeEmailService, *MockUserRepo, *MockEmailChangeTokenRepo, *MockEmailSender) {
	userRepo := new(MockUserRepo)
	emailChangeRepo := new(MockEmailChangeTokenRepo)
	emailSender := new(MockEmailSender)
	return NewChangeEmailService(userRepo, emailChangeRepo, emailSender), userRepo, emailChangeRepo, emailSender
}

func TestChangeEmail_Success(t *testing.T) {
	svc, userRepo, emailChangeRepo, emailSender := newChangeEmailService()

	userID := uuid.New()
	password := "MyPassword1!"
	hashed, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "old@example.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)
	userRepo.On("ExistsByEmail", mock.Anything, "new@example.com").Return(false, nil)
	emailChangeRepo.On("Create", mock.Anything, userID, "new@example.com", mock.AnythingOfType("string")).Return(&model.EmailChangeToken{}, nil)
	emailSender.On("SendEmailChangeConfirmation", "new@example.com", mock.AnythingOfType("string")).Return(nil)

	req := &dto.ChangeEmailRequest{NewEmail: "New@Example.com", Password: password}
	err = svc.Execute(context.Background(), userID.String(), req)

	assert.NoError(t, err)
	userRepo.AssertExpectations(t)
	emailChangeRepo.AssertExpectations(t)
	emailSender.AssertExpectations(t)
}

func TestChangeEmail_WrongPassword(t *testing.T) {
	svc, userRepo, emailChangeRepo, _ := newChangeEmailService()

	userID := uuid.New()
	hashed, err := utils.HashPassword("RealPassword1!")
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "old@example.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)

	req := &dto.ChangeEmailRequest{NewEmail: "new@example.com", Password: "WrongPassword1!"}
	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, appErrors.ErrorInvalidCredentials)
	emailChangeRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestChangeEmail_EmailAlreadyTaken(t *testing.T) {
	svc, userRepo, emailChangeRepo, _ := newChangeEmailService()

	userID := uuid.New()
	password := "MyPassword1!"
	hashed, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "old@example.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)
	userRepo.On("ExistsByEmail", mock.Anything, "taken@example.com").Return(true, nil)

	req := &dto.ChangeEmailRequest{NewEmail: "taken@example.com", Password: password}
	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, appErrors.ErrorEmailAlreadyExists)
	emailChangeRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestChangeEmail_UserNotFound(t *testing.T) {
	svc, userRepo, _, _ := newChangeEmailService()

	userID := uuid.New()
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(nil, appErrors.ErrorUserNotFound)

	req := &dto.ChangeEmailRequest{NewEmail: "new@example.com", Password: "Whatever1!"}
	err := svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, appErrors.ErrorUserNotFound)
}

func TestChangeEmail_CreateTokenFails(t *testing.T) {
	svc, userRepo, emailChangeRepo, _ := newChangeEmailService()

	userID := uuid.New()
	password := "MyPassword1!"
	hashed, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "old@example.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)
	userRepo.On("ExistsByEmail", mock.Anything, "new@example.com").Return(false, nil)

	dbErr := errors.New("database unavailable")
	emailChangeRepo.On("Create", mock.Anything, userID, "new@example.com", mock.AnythingOfType("string")).Return(nil, dbErr)

	req := &dto.ChangeEmailRequest{NewEmail: "new@example.com", Password: password}
	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, dbErr)
}

func TestChangeEmail_EmailNormalizedToLowercase(t *testing.T) {
	svc, userRepo, emailChangeRepo, emailSender := newChangeEmailService()

	userID := uuid.New()
	password := "MyPassword1!"
	hashed, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "old@example.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)
	userRepo.On("ExistsByEmail", mock.Anything, "upper@example.com").Return(false, nil)
	emailChangeRepo.On("Create", mock.Anything, userID, "upper@example.com", mock.AnythingOfType("string")).Return(&model.EmailChangeToken{}, nil)
	emailSender.On("SendEmailChangeConfirmation", "upper@example.com", mock.AnythingOfType("string")).Return(nil)

	req := &dto.ChangeEmailRequest{NewEmail: "UPPER@Example.COM", Password: password}
	err = svc.Execute(context.Background(), userID.String(), req)

	assert.NoError(t, err)
	userRepo.AssertCalled(t, "ExistsByEmail", mock.Anything, "upper@example.com")
	emailChangeRepo.AssertCalled(t, "Create", mock.Anything, userID, "upper@example.com", mock.AnythingOfType("string"))
}
