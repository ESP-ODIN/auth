package implementation

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newAvailabilityService() (*AvailabilityServiceImpl, *MockUserRepo) {
	userRepo := new(MockUserRepo)
	return NewAvailabilityService(userRepo), userRepo
}

func TestAvailability_EmailAvailable(t *testing.T) {
	svc, userRepo := newAvailabilityService()
	userRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, nil)

	resp, err := svc.Check(context.Background(), "test@example.com", "")

	require.NoError(t, err)
	require.NotNil(t, resp.EmailAvailable)
	assert.True(t, *resp.EmailAvailable)
	assert.Nil(t, resp.UsernameAvailable)
}

func TestAvailability_EmailTaken(t *testing.T) {
	svc, userRepo := newAvailabilityService()
	userRepo.On("ExistsByEmail", mock.Anything, "taken@example.com").Return(true, nil)

	resp, err := svc.Check(context.Background(), "taken@example.com", "")

	require.NoError(t, err)
	require.NotNil(t, resp.EmailAvailable)
	assert.False(t, *resp.EmailAvailable)
}

func TestAvailability_UsernameAvailable(t *testing.T) {
	svc, userRepo := newAvailabilityService()
	userRepo.On("ExistsByUsername", mock.Anything, "newuser").Return(false, nil)

	resp, err := svc.Check(context.Background(), "", "newuser")

	require.NoError(t, err)
	assert.Nil(t, resp.EmailAvailable)
	require.NotNil(t, resp.UsernameAvailable)
	assert.True(t, *resp.UsernameAvailable)
}

func TestAvailability_UsernameTaken(t *testing.T) {
	svc, userRepo := newAvailabilityService()
	userRepo.On("ExistsByUsername", mock.Anything, "takenuser").Return(true, nil)

	resp, err := svc.Check(context.Background(), "", "takenuser")

	require.NoError(t, err)
	require.NotNil(t, resp.UsernameAvailable)
	assert.False(t, *resp.UsernameAvailable)
}

func TestAvailability_BothFields(t *testing.T) {
	svc, userRepo := newAvailabilityService()
	userRepo.On("ExistsByEmail", mock.Anything, "free@example.com").Return(false, nil)
	userRepo.On("ExistsByUsername", mock.Anything, "freeuser").Return(false, nil)

	resp, err := svc.Check(context.Background(), "free@example.com", "freeuser")

	require.NoError(t, err)
	require.NotNil(t, resp.EmailAvailable)
	assert.True(t, *resp.EmailAvailable)
	require.NotNil(t, resp.UsernameAvailable)
	assert.True(t, *resp.UsernameAvailable)
	userRepo.AssertExpectations(t)
}

func TestAvailability_NoFields(t *testing.T) {
	svc, userRepo := newAvailabilityService()

	resp, err := svc.Check(context.Background(), "", "")

	require.NoError(t, err)
	assert.Nil(t, resp.EmailAvailable)
	assert.Nil(t, resp.UsernameAvailable)
	userRepo.AssertNotCalled(t, "ExistsByEmail", mock.Anything, mock.Anything)
	userRepo.AssertNotCalled(t, "ExistsByUsername", mock.Anything, mock.Anything)
}

func TestAvailability_EmailDBError(t *testing.T) {
	svc, userRepo := newAvailabilityService()
	dbErr := errors.New("database unavailable")
	userRepo.On("ExistsByEmail", mock.Anything, "test@example.com").Return(false, dbErr)

	resp, err := svc.Check(context.Background(), "test@example.com", "")

	assert.ErrorIs(t, err, dbErr)
	assert.Nil(t, resp)
}

func TestAvailability_UsernameDBError(t *testing.T) {
	svc, userRepo := newAvailabilityService()
	userRepo.On("ExistsByEmail", mock.Anything, "ok@example.com").Return(false, nil)
	dbErr := errors.New("database unavailable")
	userRepo.On("ExistsByUsername", mock.Anything, "user").Return(false, dbErr)

	resp, err := svc.Check(context.Background(), "ok@example.com", "user")

	assert.ErrorIs(t, err, dbErr)
	assert.Nil(t, resp)
}
