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
	"github.com/yeagkor/scanner-demo/payment/config"
	"github.com/yeagkor/scanner-demo/payment/internal/client"
	"github.com/yeagkor/scanner-demo/payment/internal/demoprovider"
	"github.com/yeagkor/scanner-demo/payment/internal/handler"
	cryptopaymentrepo "github.com/yeagkor/scanner-demo/payment/internal/repo/postgres/crypto_payment"
	paymentrepo "github.com/yeagkor/scanner-demo/payment/internal/repo/postgres/payment"
	referraloutbox "github.com/yeagkor/scanner-demo/payment/internal/repo/postgres/referral_outbox"
	subscriptionoutbox "github.com/yeagkor/scanner-demo/payment/internal/repo/postgres/subscription_outbox"
	cryptopayment "github.com/yeagkor/scanner-demo/payment/internal/service/crypto_payment"
	"github.com/yeagkor/scanner-demo/payment/internal/service/payment"
	paymentoutbox "github.com/yeagkor/scanner-demo/payment/internal/service/payment_outbox"
	"github.com/yeagkor/scanner-demo/protos/gen/go/env"
	"github.com/yeagkor/scanner-demo/protos/gen/go/grpc"
	paymentv0 "github.com/yeagkor/scanner-demo/protos/gen/go/payment/v0"
)

func Run(cfg *config.Config) {
	const op = "app.Run"

	l := logger.New(cfg.LogLevel)
	log := l.With("op", op)

	log.Info("starting")

	ctx, cancel := context.WithCancel(context.Background())

	keyGetter := env.NewKeyGetter()

	db := mustConnectToDatabase(ctx, cfg.DbConfig, keyGetter)

	secret, err := keyGetter.Get(cfg.InternalSecretName)
	if err != nil {
		panic(err)
	}

	authServiceConn := grpc.MustConnectToService(cfg.Clients.Auth.Address, secret)
	subscriptionServiceConn := grpc.MustConnectToService(cfg.Clients.Subscription.Address, secret)
	referralServiceConn := grpc.MustConnectToService(cfg.Clients.Referral.Address, secret)

	defer func() {
		_ = db.Close()
		_ = authServiceConn.Close()
		_ = subscriptionServiceConn.Close()
		_ = referralServiceConn.Close()
	}()

	authClient := client.NewAuthClient(authServiceConn, cfg.Clients.Auth.Timeout)
	subscriptionClient := client.NewSubscriptionClient(subscriptionServiceConn, cfg.Clients.Subscription.Timeout)
	referralClient := client.NewReferralClient(referralServiceConn, cfg.Clients.Referral.Timeout)

	cryptoPaymentRepo := cryptopaymentrepo.NewRepository(db)
	subscriptionOutboxRepo := subscriptionoutbox.NewRepository(db)
	referralOutboxRepo := referraloutbox.NewRepository(db)
	paymentRepo := paymentrepo.NewRepository(db)

	demoConfig := cfg.Providers[demoprovider.Name]
	providers := map[string]cryptopayment.ProviderSettings{
		demoprovider.Name: {Provider: demoprovider.New(db), Cfg: demoConfig},
	}

	paymentOutboxService := paymentoutbox.NewService(cfg, l, db, subscriptionOutboxRepo, referralOutboxRepo,
		subscriptionClient, referralClient)
	cryptoPaymentService := cryptopayment.NewService(cfg, l, db, cryptoPaymentRepo, paymentOutboxService,
		subscriptionClient, authClient, referralClient, providers)
	paymentService := payment.NewService(db, paymentRepo, cryptoPaymentService, paymentOutboxService, authClient)

	paymentHandler := handler.NewPaymentHandler(l, paymentService)

	address := net.JoinHostPort(cfg.GRPC.Host, fmt.Sprint(cfg.GRPC.Port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	log.Info("gRPC server is running", slog.String("addr", listener.Addr().String()))

	grpcServer := grpc.NewServer(secret)
	paymentv0.RegisterPaymentServiceServer(grpcServer, paymentHandler)

	go grpcServer.Serve(listener)

	paymentService.Start(ctx)
	cryptoPaymentService.Start(ctx)
	paymentOutboxService.Start(ctx)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	sign := <-stop

	log.Info("stopping service", slog.String("signal", sign.String()))

	grpcServer.GracefulStop()

	paymentService.Stop()
	cryptoPaymentService.Stop()
	paymentOutboxService.Stop()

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
