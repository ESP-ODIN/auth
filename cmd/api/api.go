package main

import (
	"auth/internal/handler"
	"auth/internal/middleware"
	repoImpl "auth/internal/repository/implementation"
	"auth/internal/router"
	"auth/internal/service"
	svcImpl "auth/internal/service/implementation"
	"auth/internal/utils"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/time/rate"
)

func routes(db *pgxpool.Pool, signer *utils.JWTSigner, refreshTokenTTL time.Duration, emailSender service.EmailSender, internalClient service.InternalClient) http.Handler {
	userRepo := repoImpl.NewUserRepository(db)
	refreshTokenRepo := repoImpl.NewRefreshTokenRepository(db)
	registerService := svcImpl.NewRegisterService(userRepo, signer)
	registerHandler := handler.NewRegisterHandler(registerService)
	loginService := svcImpl.NewLoginService(userRepo, refreshTokenRepo, signer, refreshTokenTTL)
	loginHandler := handler.NewLoginHandler(loginService)
	refreshTokenService := svcImpl.NewRefreshTokenService(userRepo, refreshTokenRepo, signer, refreshTokenTTL)
	refreshTokenHandler := handler.NewRefreshTokenHandler(refreshTokenService)

	tokenRepo := repoImpl.NewPasswordResetTokenRepository(db)
	resetPasswordService := svcImpl.NewResetPasswordService(tokenRepo, userRepo)
	resetPasswordHandler := handler.NewResetPasswordHandler(resetPasswordService)

	forgotPasswordService := svcImpl.NewForgotPasswordService(userRepo, tokenRepo, emailSender)
	forgotPasswordHandler := handler.NewForgotPasswordHandler(forgotPasswordService)

	changePasswordService := svcImpl.NewChangePasswordService(userRepo, refreshTokenRepo)
	changePasswordHandler := handler.NewChangePasswordHandler(changePasswordService)

	logoutService := svcImpl.NewLogoutService(refreshTokenRepo)
	logoutHandler := handler.NewLogoutHandler(logoutService)

	availabilityService := svcImpl.NewAvailabilityService(userRepo)
	availabilityHandler := handler.NewAvailabilityHandler(availabilityService)

	emailChangeTokenRepo := repoImpl.NewEmailChangeTokenRepository(db)
	changeEmailService := svcImpl.NewChangeEmailService(userRepo, emailChangeTokenRepo, emailSender)
	changeEmailHandler := handler.NewChangeEmailHandler(changeEmailService)

	confirmEmailService := svcImpl.NewConfirmEmailService(emailChangeTokenRepo, userRepo, refreshTokenRepo)
	confirmEmailHandler := handler.NewConfirmEmailHandler(confirmEmailService)

	deleteAccountService := svcImpl.NewDeleteAccountService(userRepo, internalClient)
	deleteAccountHandler := handler.NewDeleteAccountHandler(deleteAccountService)

	// Rate limiting: 1 request per second, burst of 5
	rateLimiter := middleware.NewRateLimiter(rate.Every(1*time.Second), 5)
	authMw := middleware.AuthMiddleware(signer)

	return router.SetupRouter(registerHandler, loginHandler, refreshTokenHandler, resetPasswordHandler, forgotPasswordHandler, changePasswordHandler, logoutHandler, availabilityHandler, changeEmailHandler, confirmEmailHandler, deleteAccountHandler, rateLimiter.Limit(), authMw, handler.NewJWKSHandler(signer))
}
