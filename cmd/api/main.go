package main

import (
	"auth/config"
	"auth/db"
	svcImpl "auth/internal/service/implementation"
	"auth/internal/utils"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
)

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	_ = godotenv.Load() // .env optionnel : absent en Docker/CI, les variables viennent alors de l'environnement
	if err := run(); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}

}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	signer, err := utils.LoadJWTSigner(cfg.JWTPrivateKeyPath, cfg.JWTKeyID, cfg.JWTIssuer, cfg.JWTAudience, cfg.AccessTokenTTL)
	if err != nil {
		stop()
		return err
	}
	defer stop()

	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	slog.Info("connected to database")

	emailSender := svcImpl.NewSMTPEmailService(
		cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUser, cfg.SMTPPassword, cfg.SMTPFrom, cfg.FrontendURL,
	)

	internalClient := svcImpl.NewHTTPInternalClient(cfg.MarketplaceURL, cfg.SocialURL, cfg.ServiceKey)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           routes(pool, signer, cfg.RefreshTokenTTL, emailSender, internalClient),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return err
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	slog.Info("API listening", "address", listener.Addr().String())
	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return err
		}
		slog.Info("API stopped")
		return nil
	}
}
