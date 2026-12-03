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

func newLogoutService() (*LogoutServiceImpl, *MockRefreshTokenRepo) {
	refreshRepo := new(MockRefreshTokenRepo)
	return NewLogoutService(refreshRepo), refreshRepo
}

func TestLogout_RevokeSingleToken_Success(t *testing.T) {
	svc, refreshRepo := newLogoutService()

	userID := uuid.New()
	token := "my-refresh-token"
	tokenHash := utils.HashRefreshToken(token)

	stored := &model.RefreshToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	refreshRepo.On("GetByToken", mock.Anything, tokenHash).Return(stored, nil)
	refreshRepo.On("RevokeRefreshToken", mock.Anything, tokenHash).Return(nil)

	err := svc.Execute(context.Background(), userID.String(), &dto.LogoutRequest{RefreshToken: token}, false)

	assert.NoError(t, err)
	refreshRepo.AssertExpectations(t)
}

func TestLogout_TokenNotFound_Still204(t *testing.T) {
	svc, refreshRepo := newLogoutService()

	userID := uuid.New()
	token := "unknown-token"
	tokenHash := utils.HashRefreshToken(token)

	refreshRepo.On("GetByToken", mock.Anything, tokenHash).Return(nil, appErrors.ErrorRefreshTokenNotFound)

	err := svc.Execute(context.Background(), userID.String(), &dto.LogoutRequest{RefreshToken: token}, false)

	assert.NoError(t, err)
	refreshRepo.AssertNotCalled(t, "RevokeRefreshToken", mock.Anything, mock.Anything)
}

func TestLogout_TokenBelongsToDifferentUser_NoRevoke(t *testing.T) {
	svc, refreshRepo := newLogoutService()

	ownerID := uuid.New()
	callerID := uuid.New()
	token := "stolen-token"
	tokenHash := utils.HashRefreshToken(token)

	stored := &model.RefreshToken{
		ID:        uuid.New(),
		UserID:    ownerID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	refreshRepo.On("GetByToken", mock.Anything, tokenHash).Return(stored, nil)

	err := svc.Execute(context.Background(), callerID.String(), &dto.LogoutRequest{RefreshToken: token}, false)

	assert.NoError(t, err)
	refreshRepo.AssertNotCalled(t, "RevokeRefreshToken", mock.Anything, mock.Anything)
}

func TestLogout_RevokeAll_Success(t *testing.T) {
	svc, refreshRepo := newLogoutService()

	userID := uuid.New()

	refreshRepo.On("RevokeAllRefreshTokensForUser", mock.Anything, userID.String()).Return(nil)

	err := svc.Execute(context.Background(), userID.String(), &dto.LogoutRequest{RefreshToken: "any"}, true)

	assert.NoError(t, err)
	refreshRepo.AssertExpectations(t)
	refreshRepo.AssertNotCalled(t, "GetByToken", mock.Anything, mock.Anything)
}

func TestLogout_RevokeAll_DBError(t *testing.T) {
	svc, refreshRepo := newLogoutService()

	userID := uuid.New()
	dbErr := errors.New("database unavailable")

	refreshRepo.On("RevokeAllRefreshTokensForUser", mock.Anything, userID.String()).Return(dbErr)

	err := svc.Execute(context.Background(), userID.String(), &dto.LogoutRequest{RefreshToken: "any"}, true)

	assert.ErrorIs(t, err, dbErr)
}

func TestLogout_GetByToken_DBError_Swallowed(t *testing.T) {
	svc, refreshRepo := newLogoutService()

	userID := uuid.New()
	token := "some-token"
	tokenHash := utils.HashRefreshToken(token)

	refreshRepo.On("GetByToken", mock.Anything, tokenHash).Return(nil, errors.New("database unavailable"))

	err := svc.Execute(context.Background(), userID.String(), &dto.LogoutRequest{RefreshToken: token}, false)

	assert.NoError(t, err)
}
