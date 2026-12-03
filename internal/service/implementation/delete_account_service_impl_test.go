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

func newDeleteAccountService() (*DeleteAccountService, *MockUserRepo, *MockInternalClient) {
	userRepo := new(MockUserRepo)
	client := new(MockInternalClient)
	return NewDeleteAccountService(userRepo, client), userRepo, client
}

func TestDeleteAccount_Success(t *testing.T) {
	svc, userRepo, client := newDeleteAccountService()

	userID := uuid.New()
	password := "MyPassword1!"
	hashed, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "user@test.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)
	client.On("NotifyMarketplaceAccountDeleted", mock.Anything, userID.String(), true).Return(nil)
	client.On("NotifySocialAccountDeleted", mock.Anything, userID.String()).Return(nil)
	userRepo.On("Delete", mock.Anything, userID).Return(nil)

	req := &dto.DeleteAccountRequest{Password: password, DeleteAgents: true}
	err = svc.Execute(context.Background(), userID.String(), req)

	assert.NoError(t, err)
	userRepo.AssertExpectations(t)
	client.AssertExpectations(t)
}

func TestDeleteAccount_WrongPassword(t *testing.T) {
	svc, userRepo, client := newDeleteAccountService()

	userID := uuid.New()
	hashed, err := utils.HashPassword("RealPassword1!")
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "user@test.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)

	req := &dto.DeleteAccountRequest{Password: "WrongPassword1!", DeleteAgents: false}
	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, appErrors.ErrorInvalidCredentials)
	client.AssertNotCalled(t, "NotifyMarketplaceAccountDeleted", mock.Anything, mock.Anything, mock.Anything)
	userRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
}

func TestDeleteAccount_MarketplaceFails_502(t *testing.T) {
	svc, userRepo, client := newDeleteAccountService()

	userID := uuid.New()
	password := "MyPassword1!"
	hashed, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "user@test.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)
	client.On("NotifyMarketplaceAccountDeleted", mock.Anything, userID.String(), false).Return(errors.New("connection refused"))

	req := &dto.DeleteAccountRequest{Password: password, DeleteAgents: false}
	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, appErrors.ErrorBadGateway)
	client.AssertNotCalled(t, "NotifySocialAccountDeleted", mock.Anything, mock.Anything)
	userRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
}

func TestDeleteAccount_SocialFails_502(t *testing.T) {
	svc, userRepo, client := newDeleteAccountService()

	userID := uuid.New()
	password := "MyPassword1!"
	hashed, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "user@test.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)
	client.On("NotifyMarketplaceAccountDeleted", mock.Anything, userID.String(), false).Return(nil)
	client.On("NotifySocialAccountDeleted", mock.Anything, userID.String()).Return(errors.New("connection refused"))

	req := &dto.DeleteAccountRequest{Password: password, DeleteAgents: false}
	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, appErrors.ErrorBadGateway)
	userRepo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
}

func TestDeleteAccount_UserNotFound(t *testing.T) {
	svc, userRepo, _ := newDeleteAccountService()

	userID := uuid.New()
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(nil, appErrors.ErrorUserNotFound)

	req := &dto.DeleteAccountRequest{Password: "Whatever1!", DeleteAgents: false}
	err := svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, appErrors.ErrorUserNotFound)
}

func TestDeleteAccount_DeleteFails(t *testing.T) {
	svc, userRepo, client := newDeleteAccountService()

	userID := uuid.New()
	password := "MyPassword1!"
	hashed, err := utils.HashPassword(password)
	require.NoError(t, err)

	user := &model.User{ID: userID, Email: "user@test.com", Password: hashed, IsActive: true}
	userRepo.On("FindByID", mock.Anything, userID.String()).Return(user, nil)
	client.On("NotifyMarketplaceAccountDeleted", mock.Anything, userID.String(), false).Return(nil)
	client.On("NotifySocialAccountDeleted", mock.Anything, userID.String()).Return(nil)

	dbErr := errors.New("database unavailable")
	userRepo.On("Delete", mock.Anything, userID).Return(dbErr)

	req := &dto.DeleteAccountRequest{Password: password, DeleteAgents: false}
	err = svc.Execute(context.Background(), userID.String(), req)

	assert.ErrorIs(t, err, dbErr)
}
