package implementation

import (
	"auth/internal/model"
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

// MockUserRepo est un mock partagé pour UserRepository
type MockUserRepo struct {
	mock.Mock
}

func (m *MockUserRepo) Create(ctx context.Context, user *model.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	args := m.Called(ctx, email)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepo) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	args := m.Called(ctx, username)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

func (m *MockUserRepo) FindByID(ctx context.Context, id string) (*model.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.User), args.Error(1)
}

// MockRefreshTokenRepo est un mock partagé pour RefreshTokenRepository
type MockRefreshTokenRepo struct {
	mock.Mock
}

func (m *MockRefreshTokenRepo) Create(ctx context.Context, refreshToken *model.RefreshToken) error {
	args := m.Called(ctx, refreshToken)
	return args.Error(0)
}

func (m *MockRefreshTokenRepo) GetByToken(ctx context.Context, tokenHash string) (*model.RefreshToken, error) {
	args := m.Called(ctx, tokenHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.RefreshToken), args.Error(1)
}

func (m *MockRefreshTokenRepo) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	args := m.Called(ctx, tokenHash)
	return args.Error(0)
}

func (m *MockRefreshTokenRepo) RevokeAllRefreshTokensForUser(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockUserRepo) Delete(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func (m *MockUserRepo) UpdatePassword(ctx context.Context, userID uuid.UUID, hashedPassword string) error {
	args := m.Called(ctx, userID, hashedPassword)
	return args.Error(0)
}

func (m *MockUserRepo) UpdateEmail(ctx context.Context, userID uuid.UUID, newEmail string) error {
	args := m.Called(ctx, userID, newEmail)
	return args.Error(0)
}

// MockEmailChangeTokenRepo est un mock partagé pour EmailChangeTokenRepository
type MockEmailChangeTokenRepo struct {
	mock.Mock
}

func (m *MockEmailChangeTokenRepo) Create(ctx context.Context, userID uuid.UUID, newEmail, tokenHash string) (*model.EmailChangeToken, error) {
	args := m.Called(ctx, userID, newEmail, tokenHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.EmailChangeToken), args.Error(1)
}

func (m *MockEmailChangeTokenRepo) FindByTokenHash(ctx context.Context, tokenHash string) (*model.EmailChangeToken, error) {
	args := m.Called(ctx, tokenHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.EmailChangeToken), args.Error(1)
}

func (m *MockEmailChangeTokenRepo) MarkUsedAndInvalidateOthers(ctx context.Context, tokenID, userID uuid.UUID) error {
	args := m.Called(ctx, tokenID, userID)
	return args.Error(0)
}

func (m *MockEmailChangeTokenRepo) ConfirmEmailChange(ctx context.Context, tokenID, userID uuid.UUID, newEmail string) error {
	args := m.Called(ctx, tokenID, userID, newEmail)
	return args.Error(0)
}

// MockEmailSender est un mock partagé pour EmailSender
type MockEmailSender struct {
	mock.Mock
}

func (m *MockEmailSender) SendResetEmail(to, token string) error {
	args := m.Called(to, token)
	return args.Error(0)
}

func (m *MockEmailSender) SendEmailChangeConfirmation(to, token string) error {
	args := m.Called(to, token)
	return args.Error(0)
}

// MockInternalClient est un mock partagé pour InternalClient
type MockInternalClient struct {
	mock.Mock
}

func (m *MockInternalClient) NotifyMarketplaceAccountDeleted(ctx context.Context, userID string, deleteAgents bool) error {
	args := m.Called(ctx, userID, deleteAgents)
	return args.Error(0)
}

func (m *MockInternalClient) NotifySocialAccountDeleted(ctx context.Context, userID string) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}
