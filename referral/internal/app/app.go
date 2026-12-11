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

	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/protos/gen/go/env"
	"github.com/yeagkor/scanner-demo/protos/gen/go/grpc"
	referralv0 "github.com/yeagkor/scanner-demo/protos/gen/go/referral/v0"
	"github.com/yeagkor/scanner-demo/referral/config"
	"github.com/yeagkor/scanner-demo/referral/internal/client"
	"github.com/yeagkor/scanner-demo/referral/internal/handler"
	earningrepo "github.com/yeagkor/scanner-demo/referral/internal/repo/postgres/earning"
	profilerepo "github.com/yeagkor/scanner-demo/referral/internal/repo/postgres/profile"
	refereebenefitrepo "github.com/yeagkor/scanner-demo/referral/internal/repo/postgres/referee_benefit"
	refereeclaimrepo "github.com/yeagkor/scanner-demo/referral/internal/repo/postgres/referee_claim"
	withdrawalrepo "github.com/yeagkor/scanner-demo/referral/internal/repo/postgres/withdrawal"
	"github.com/yeagkor/scanner-demo/referral/internal/service/earning"
	"github.com/yeagkor/scanner-demo/referral/internal/service/profile"
	refereebenefit "github.com/yeagkor/scanner-demo/referral/internal/service/referee_benefit"
	refereeclaim "github.com/yeagkor/scanner-demo/referral/internal/service/referee_claim"
	"github.com/yeagkor/scanner-demo/referral/internal/service/referral"
	"github.com/yeagkor/scanner-demo/referral/internal/service/withdrawal"
)

func Run(cfg *config.Config) {
	const op = "app.Run"

	l := logger.New(cfg.LogLevel)
	log := l.With("op", op)

	log.Info("starting")

	if cfg.Percent <= 0 || cfg.Percent > 100 {
		panic(fmt.Sprintf("%s: invalid percent: %d", op, cfg.Percent))
	}
	if cfg.MaxRefereeDiscountPercent <= 0 || cfg.MaxRefereeDiscountPercent > 100 {
		panic(fmt.Sprintf("%s: invalid max_referee_discount_percent: %d", op, cfg.MaxRefereeDiscountPercent))
	}

	ctx, cancel := context.WithCancel(context.Background())

	keyGetter := env.NewKeyGetter()

	db := mustConnectToDatabase(ctx, cfg.DbConfig, keyGetter)

	secret, err := keyGetter.Get(cfg.InternalSecretName)
	if err != nil {
		panic(err)
	}

	authServiceConn := grpc.MustConnectToService(cfg.Clients.Auth.Address, secret)

	authClient := client.NewAuthClient(authServiceConn, cfg.Clients.Auth.Timeout)

	defer func() {
		_ = db.Close()
		_ = authServiceConn.Close()
	}()

	profileRepo := profilerepo.NewRepository(db)
	earningRepo := earningrepo.NewRepository(db)
	withdrawalRepo := withdrawalrepo.NewRepository(db)
	refereeBenefitRepo := refereebenefitrepo.NewRepository(db)
	refereeClaimRepo := refereeclaimrepo.NewRepository(db)

	profileService := profile.NewService(db, cfg, log, profileRepo, authClient)
	earningService := earning.NewService(db, cfg, log, earningRepo, profileService, authClient)
	withdrawalService := withdrawal.NewService(db, cfg, log, withdrawalRepo, profileService, authClient)
	refereeBenefitService := refereebenefit.NewService(refereeBenefitRepo, authClient, cfg.MaxRefereeDiscountPercent)
	refereeClaimService := refereeclaim.NewService(db, refereeClaimRepo, profileService, refereeBenefitService, authClient)

	referralService := referral.NewService(cfg, profileService, earningService, withdrawalService,
		refereeBenefitService, refereeClaimService, authClient)

	referralHandler := handler.NewReferralHandler(l, referralService)

	address := net.JoinHostPort(cfg.GRPC.Host, fmt.Sprint(cfg.GRPC.Port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	log.Info("gRPC server is running", slog.String("addr", listener.Addr().String()))

	grpcServer := grpc.NewServer(secret)
	referralv0.RegisterReferralServiceServer(grpcServer, referralHandler)

	go grpcServer.Serve(listener)

	earningService.Start(ctx)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	sign := <-stop

	log.Info("stopping service", slog.String("signal", sign.String()))

	grpcServer.GracefulStop()

	earningService.Stop()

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
