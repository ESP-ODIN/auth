package implementation

import (
	"auth/internal/dto"
	appErrors "auth/internal/errors"
	"auth/internal/repository"
	"auth/internal/utils"
	"context"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// dummyHash is a pre-computed bcrypt hash (cost 10, same as registration) used
// to perform a timing-safe comparison when the requested email does not exist.
var dummyHash = []byte("$2a$10$41aQ2WRwAktZbJWssyP/tuyVaA3McETwcF2lQgKzhp1zmW8C5xVAq")

type LoginServiceImpl struct {
	userRepository         repository.UserRepository
	refreshTokenRepository repository.RefreshTokenRepository
	signer                 *utils.JWTSigner
	refreshTokenTTL        time.Duration
}

func NewLoginService(userRepository repository.UserRepository, refreshTokenRepository repository.RefreshTokenRepository, signer *utils.JWTSigner, refreshTokenTTL time.Duration) *LoginServiceImpl {
	return &LoginServiceImpl{
		userRepository:         userRepository,
		refreshTokenRepository: refreshTokenRepository,
		signer:                 signer,
		refreshTokenTTL:        refreshTokenTTL,
	}
}

func (s *LoginServiceImpl) Login(ctx context.Context, req *dto.LoginRequest) (*dto.LoginResponse, error) {
	if len(req.Password) > 72 {
		return nil, appErrors.ErrorPasswordTooLong
	}

	email := utils.NormalizeEmail(req.Email)
	user, err := s.userRepository.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, appErrors.ErrorUserNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
			return nil, appErrors.ErrorInvalidCredentials
		}
		return nil, err
	}

	if !utils.ComparePassword(user.Password, req.Password) {
		return nil, appErrors.ErrorInvalidCredentials
	}

	// Un compte désactivé ne peut pas se connecter. Même erreur générique, vérifiée après le mot de passe,
	// pour ne pas révéler l'état d'un compte à quelqu'un qui n'en connaît pas le mot de passe.
	if !user.IsActive {
		return nil, appErrors.ErrorInvalidCredentials
	}

	token, err := s.signer.GenerateJWT(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	// Refresh token : le client reçoit le token en clair, la base ne garde que son hash.
	refreshToken, record, err := newRefreshToken(user.ID, s.refreshTokenTTL)
	if err != nil {
		return nil, err
	}
	if err := s.refreshTokenRepository.Create(ctx, record); err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		User:         dto.NewUserResponse(user),
		AccessToken:  token,
		RefreshToken: refreshToken,
	}, nil
}
