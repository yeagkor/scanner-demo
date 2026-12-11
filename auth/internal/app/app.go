package app

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yeagkor/scanner-demo/auth/config"
	"github.com/yeagkor/scanner-demo/auth/internal/client"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/handler"
	"github.com/yeagkor/scanner-demo/auth/internal/repo/postgres"
	"github.com/yeagkor/scanner-demo/auth/internal/service/auth"
	"github.com/yeagkor/scanner-demo/auth/internal/service/credentials"
	referralclaimoutbox "github.com/yeagkor/scanner-demo/auth/internal/service/referral_claim_outbox"
	"github.com/yeagkor/scanner-demo/auth/internal/service/registration"
	"github.com/yeagkor/scanner-demo/auth/internal/service/session"
	"github.com/yeagkor/scanner-demo/auth/internal/service/telegram"
	telegramoutbox "github.com/yeagkor/scanner-demo/auth/internal/service/telegram_outbox"
	"github.com/yeagkor/scanner-demo/auth/internal/service/twofa"
	"github.com/yeagkor/scanner-demo/auth/internal/service/user"
	"github.com/yeagkor/scanner-demo/auth/pkg/email"
	"github.com/yeagkor/scanner-demo/auth/pkg/encryption"
	"github.com/yeagkor/scanner-demo/auth/pkg/hash"
	"github.com/yeagkor/scanner-demo/auth/pkg/jwt"
	"github.com/yeagkor/scanner-demo/auth/pkg/totp"
	"github.com/yeagkor/scanner-demo/internal/logger"
	authv0 "github.com/yeagkor/scanner-demo/protos/gen/go/auth/v0"
	"github.com/yeagkor/scanner-demo/protos/gen/go/env"
	"github.com/yeagkor/scanner-demo/protos/gen/go/grpc"
)

type mailWorker interface {
	Start(context.Context)
	Stop()
	SendConfirmationCode(context.Context, string, string, email.CodePurpose) error
	SendResetURL(context.Context, string, string) error
}

type TestSMTP struct {
}

func (w *TestSMTP) Start(parent context.Context) {
	return
}

func (w *TestSMTP) Stop() {
	return
}

func (w *TestSMTP) SendConfirmationCode(ctx context.Context, email string, code string, purpose email.CodePurpose) error {
	fmt.Println(email, code)
	return nil
}

func (w *TestSMTP) SendResetURL(ctx context.Context, email string, url string) error {
	fmt.Println(email, url)
	return nil
}

func Run(cfg *config.Config) {
	const op = "app.Run"

	l := logger.New(cfg.LogLevel)
	log := l.With("op", op)

	log.Info("starting")

	ctx, cancel := context.WithCancel(context.Background())

	keyGetter := env.NewKeyGetter()

	db := mustConnectToDatabase(ctx, cfg.DbConfig, keyGetter)

	registrationLimiter := entity.NewFailsLimiter(cfg.FailsLimiter.MaxFailsInWindow, cfg.FailsLimiter.WindowDuration,
		cfg.FailsLimiter.BanTime, cfg.FailsLimiter.CleanupInterval)
	sessionLimiter := entity.NewFailsLimiter(cfg.FailsLimiter.MaxFailsInWindow, cfg.FailsLimiter.WindowDuration,
		cfg.FailsLimiter.BanTime, cfg.FailsLimiter.CleanupInterval)

	secret, err := keyGetter.Get(cfg.InternalSecretName)
	if err != nil {
		panic(err)
	}

	subscriptionServiceConn := grpc.MustConnectToService(cfg.Clients.Subscription.Address, secret)
	referralServiceConn := grpc.MustConnectToService(cfg.Clients.Referral.Address, secret)

	defer func() {
		_ = db.Close()
		_ = subscriptionServiceConn.Close()
		_ = referralServiceConn.Close()
	}()

	subscriptionClient := client.NewSubscriptionClient(subscriptionServiceConn, cfg.Clients.Subscription.Timeout)
	referralClient := client.NewReferralClient(referralServiceConn, cfg.Clients.Referral.Timeout)
	gatewayClient := client.DisabledGateway{}

	userRepo := postgres.NewUserRepository(db)
	tokenRepo := postgres.NewRefreshTokenRepository(db)
	sessionRepo := postgres.NewSessionRepository(db)
	pendingRegistrationRepo := postgres.NewPendingRegistrationRepository(db)
	pendingResetRepo := postgres.NewPendingResetRepository(db)
	pendingTotpEnablingRepo := postgres.NewPendingTotpEnablingRepository(db)
	pendingTotpDisablingRepo := postgres.NewPendingTotpDisablingRepository(db)
	pendingTelegramLinkRepo := postgres.NewPendingTelegramLinkRepository(db)
	telegramOutboxRepo := postgres.NewTelegramUnlinkOutboxRepository(db)
	referralClaimOutboxRepo := postgres.NewReferralClaimOutboxRepository(db)

	hashWorker := hash.NewBcryptHashWorker(cfg.Password.HashCost)
	tokenWorker := jwt.NewTokenWorker(keyGetter, jwt.Config{
		AccessKeyName:   cfg.AccessKeyName,
		RefreshKeyName:  cfg.RefreshKeyName,
		AccessTokenTTL:  cfg.AccessTokenTTL,
		RefreshTokenTTL: cfg.RefreshTokenTTL,
	})
	totpWorker := totp.NewWorker()
	encryptWorker := encryption.NewWorker(keyGetter, cfg.TotpEncryptionKeyName)

	var smtpWorker mailWorker = &TestSMTP{}
	if !cfg.SMTP.UseTestWorker {
		smtpWorker = mustSetupSMTPWorker(cfg.SMTP, l, keyGetter)
	}

	userService := user.NewService(cfg, log, userRepo)
	referralClaimOutboxService := referralclaimoutbox.NewService(cfg, log, db, referralClaimOutboxRepo, referralClient)
	registrationService := registration.NewService(cfg, log, db, registrationLimiter, userRepo,
		pendingRegistrationRepo, hashWorker, smtpWorker, referralClient, referralClaimOutboxService)
	twoFaService := twofa.NewService(cfg, log, db, pendingTotpEnablingRepo, pendingTotpDisablingRepo,
		userRepo, totpWorker, encryptWorker, smtpWorker, userService)
	sessionService := session.NewService(cfg, log, db, sessionLimiter, userRepo, sessionRepo,
		tokenRepo, hashWorker, tokenWorker, twoFaService, userService, subscriptionClient)
	credentialsService := credentials.NewService(cfg, log, db, userRepo,
		pendingResetRepo, hashWorker, smtpWorker, sessionService, twoFaService)

	telegramOutboxService := telegramoutbox.NewService(cfg, log, db, telegramOutboxRepo, gatewayClient)
	telegramService := telegram.NewService(cfg, log, db, pendingTelegramLinkRepo,
		userRepo, twoFaService, userService, telegramOutboxService)

	authService := auth.NewService(registrationService, sessionService,
		credentialsService, userService, twoFaService, telegramService)

	authHandler := handler.NewAuthHandler(l, authService)

	address := net.JoinHostPort(cfg.GRPC.Host, fmt.Sprint(cfg.GRPC.Port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	log.Info("gRPC server is running", slog.String("addr", listener.Addr().String()))

	grpcServer := grpc.NewServer(secret)
	authv0.RegisterAuthServiceServer(grpcServer, authHandler)

	go grpcServer.Serve(listener)

	smtpWorker.Start(ctx)
	registrationLimiter.Start(ctx)
	sessionLimiter.Start(ctx)
	sessionService.Start(ctx)
	telegramOutboxService.Start(ctx)
	referralClaimOutboxService.Start(ctx)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	sign := <-stop

	log.Info("stopping service", slog.String("signal", sign.String()))

	grpcServer.GracefulStop()

	registrationLimiter.Stop()
	sessionLimiter.Stop()
	sessionService.Stop()
	telegramOutboxService.Stop()
	referralClaimOutboxService.Stop()
	smtpWorker.Stop()

	cancel()

	log.Info("stopped")
}

func mustConnectToDatabase(parent context.Context, cfg config.DatabaseConfig, keyGetter *env.SecretKeyGetter) *sql.DB {
	dbUser, err := keyGetter.Get(cfg.User)
	if err != nil {
		panic(err)
	}
	password, err := keyGetter.Get(cfg.Password)
	if err != nil {
		panic(err)
	}
	host, err := keyGetter.Get(cfg.Host)
	if err != nil {
		panic(err)
	}
	port, err := keyGetter.Get(cfg.Port)
	if err != nil {
		panic(err)
	}
	database, err := keyGetter.Get(cfg.Database)
	if err != nil {
		panic(err)
	}

	dbConnStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, password, host, port, database)

	db, err := sql.Open("postgres", dbConnStr)
	if err != nil {
		panic(err)
	}

	ctx, cancel := context.WithTimeout(parent, time.Second*5)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		panic(err)
	}

	db.SetMaxOpenConns(cfg.DbMaxOpenConns)
	db.SetMaxIdleConns(cfg.DbMaxIdleConns)
	db.SetConnMaxLifetime(cfg.DbConnMaxLifeTime)
	db.SetConnMaxIdleTime(cfg.DbConnMaxIdleTime)

	return db
}

func mustSetupSMTPWorker(cfg config.SMTPConfig, log *logger.Logger, keyGetter *env.SecretKeyGetter) *email.SMTPEmailWorker {
	host, err := keyGetter.Get(cfg.SMTPHost)
	if err != nil {
		panic(err)
	}
	port, err := keyGetter.Get(cfg.SMTPPort)
	if err != nil {
		panic(err)
	}
	username, err := keyGetter.Get(cfg.Username)
	if err != nil {
		panic(err)
	}
	password, err := keyGetter.Get(cfg.Password)
	if err != nil {
		panic(err)
	}
	fromEmail, err := keyGetter.Get(cfg.FromEmail)
	if err != nil {
		panic(err)
	}
	fromName, err := keyGetter.Get(cfg.FromName)
	if err != nil {
		panic(err)
	}

	return email.NewSMTPEmailWorker(&email.Config{
		SMTPHost:  host,
		SMTPPort:  port,
		Username:  username,
		Password:  password,
		FromEmail: fromEmail,
		FromName:  fromName,
	}, log)
}
