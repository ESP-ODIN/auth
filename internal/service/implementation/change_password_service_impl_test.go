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

func newChangePasswordService() (*ChangePasswordService, *MockUserRepo, *MockRefreshTokenRepo) {
	userRepo := new(MockUserRepo)
	refreshRepo := new(MockRefreshTokenRepo)
	return NewChangePasswordService(userRepo, refreshRepo), userRepo, refreshRepo
}

func TestChangePassword_Success(t *testing.T) {
	svc, userRepo, refreshRepo := newChangePasswordService()

	userID := uuid.New()
	currentPass := "OldPassword1!"
	hashed, err := utils.HashPassword(currentPass)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "user@test.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)
	userRepo.On("UpdatePassword", mock.Anything, userID, mock.AnythingOfType("string")).Return(nil)
	refreshRepo.On("RevokeAllRefreshTokensForUser", mock.Anything, userID.String()).Return(nil)

	req := &dto.ChangePasswordRequest{
		CurrentPassword: currentPass,
		NewPassword:     "NewPassword1!",
	}

	err = svc.Execute(context.Background(), userID.String(), req)

	assert.NoError(t, err)
	userRepo.AssertExpectations(t)
	refreshRepo.AssertExpectations(t)

	// Verify the saved password is a new bcrypt hash of the new password
	savedHash := userRepo.Calls[1].Arguments.Get(2).(string)
	assert.True(t, utils.ComparePassword(savedHash, "NewPassword1!"))
}

func TestChangePassword_WrongCurrentPassword(t *testing.T) {
	svc, userRepo, refreshRepo := newChangePasswordService()

	userID := uuid.New()
	hashed, err := utils.HashPassword("RealPassword1!")
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "user@test.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)

	req := &dto.ChangePasswordRequest{
		CurrentPassword: "WrongPassword1!",
		NewPassword:     "NewPassword1!",
	}

	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, appErrors.ErrorInvalidCredentials)
	userRepo.AssertNotCalled(t, "UpdatePassword", mock.Anything, mock.Anything, mock.Anything)
	refreshRepo.AssertNotCalled(t, "RevokeAllRefreshTokensForUser", mock.Anything, mock.Anything)
}

func TestChangePassword_SamePassword(t *testing.T) {
	svc, userRepo, refreshRepo := newChangePasswordService()

	userID := uuid.New()
	password := "SamePassword1!"
	hashed, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "user@test.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)

	req := &dto.ChangePasswordRequest{
		CurrentPassword: password,
		NewPassword:     password,
	}

	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, appErrors.ErrorSamePassword)
	userRepo.AssertNotCalled(t, "UpdatePassword", mock.Anything, mock.Anything, mock.Anything)
	refreshRepo.AssertNotCalled(t, "RevokeAllRefreshTokensForUser", mock.Anything, mock.Anything)
}

func TestChangePassword_UserNotFound(t *testing.T) {
	svc, userRepo, refreshRepo := newChangePasswordService()

	userID := uuid.New()
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(nil, appErrors.ErrorUserNotFound)

	req := &dto.ChangePasswordRequest{
		CurrentPassword: "Whatever1!",
		NewPassword:     "NewPassword1!",
	}

	err := svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, appErrors.ErrorUserNotFound)
	userRepo.AssertNotCalled(t, "UpdatePassword", mock.Anything, mock.Anything, mock.Anything)
	refreshRepo.AssertNotCalled(t, "RevokeAllRefreshTokensForUser", mock.Anything, mock.Anything)
}

func TestChangePassword_UpdatePasswordFails(t *testing.T) {
	svc, userRepo, refreshRepo := newChangePasswordService()

	userID := uuid.New()
	currentPass := "OldPassword1!"
	hashed, err := utils.HashPassword(currentPass)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "user@test.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)

	dbErr := errors.New("database unavailable")
	userRepo.On("UpdatePassword", mock.Anything, userID, mock.AnythingOfType("string")).Return(dbErr)

	req := &dto.ChangePasswordRequest{
		CurrentPassword: currentPass,
		NewPassword:     "NewPassword1!",
	}

	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, dbErr)
	refreshRepo.AssertNotCalled(t, "RevokeAllRefreshTokensForUser", mock.Anything, mock.Anything)
}

func TestChangePassword_RevokeTokensFails(t *testing.T) {
	svc, userRepo, refreshRepo := newChangePasswordService()

	userID := uuid.New()
	currentPass := "OldPassword1!"
	hashed, err := utils.HashPassword(currentPass)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "user@test.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)
	userRepo.On("UpdatePassword", mock.Anything, userID, mock.AnythingOfType("string")).Return(nil)

	dbErr := errors.New("database unavailable")
	refreshRepo.On("RevokeAllRefreshTokensForUser", mock.Anything, userID.String()).Return(dbErr)

	req := &dto.ChangePasswordRequest{
		CurrentPassword: currentPass,
		NewPassword:     "NewPassword1!",
	}

	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, dbErr)
}
