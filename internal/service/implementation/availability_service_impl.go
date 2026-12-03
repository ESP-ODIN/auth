package implementation

import (
	"auth/internal/dto"
	"auth/internal/repository"
	"context"
)

type AvailabilityServiceImpl struct {
	userRepository repository.UserRepository
}

func NewAvailabilityService(userRepository repository.UserRepository) *AvailabilityServiceImpl {
	return &AvailabilityServiceImpl{userRepository: userRepository}
}

func (s *AvailabilityServiceImpl) Check(ctx context.Context, email, username string) (*dto.AvailabilityResponse, error) {
	resp := &dto.AvailabilityResponse{}

	if email != "" {
		exists, err := s.userRepository.ExistsByEmail(ctx, email)
		if err != nil {
			return nil, err
		}
		available := !exists
		resp.EmailAvailable = &available
	}

	if username != "" {
		exists, err := s.userRepository.ExistsByUsername(ctx, username)
		if err != nil {
			return nil, err
		}
		available := !exists
		resp.UsernameAvailable = &available
	}

	return resp, nil
}
