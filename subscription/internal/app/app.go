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
	subscriptionv0 "github.com/yeagkor/scanner-demo/protos/gen/go/subscription/v0"
	"github.com/yeagkor/scanner-demo/subscription/config"
	"github.com/yeagkor/scanner-demo/subscription/internal/client"
	"github.com/yeagkor/scanner-demo/subscription/internal/handler"
	outboxrepo "github.com/yeagkor/scanner-demo/subscription/internal/repo/postgres/event_outbox"
	pricingrepo "github.com/yeagkor/scanner-demo/subscription/internal/repo/postgres/plan_pricing"
	catalogrepo "github.com/yeagkor/scanner-demo/subscription/internal/repo/postgres/subscription_catalog"
	planrepo "github.com/yeagkor/scanner-demo/subscription/internal/repo/postgres/subscription_plan"
	subscriptionrepo "github.com/yeagkor/scanner-demo/subscription/internal/repo/postgres/user_subscription"
	eventoutbox "github.com/yeagkor/scanner-demo/subscription/internal/service/event_outbox"
	planpricing "github.com/yeagkor/scanner-demo/subscription/internal/service/plan_pricing"
	"github.com/yeagkor/scanner-demo/subscription/internal/service/subscription"
	subscriptioncatalog "github.com/yeagkor/scanner-demo/subscription/internal/service/subscription_catalog"
	subscriptionplan "github.com/yeagkor/scanner-demo/subscription/internal/service/subscription_plan"
	usersubscription "github.com/yeagkor/scanner-demo/subscription/internal/service/user_subscription"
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
	paymentServiceConn := grpc.MustConnectToService(cfg.Clients.Payment.Address, secret)

	defer func() {
		_ = db.Close()
		_ = authServiceConn.Close()
		_ = paymentServiceConn.Close()
	}()

	gatewayClient := client.DemoGateway{}
	authClient := client.NewAuthClient(authServiceConn, cfg.Clients.Auth.Timeout)
	paymentClient := client.NewPaymentClient(paymentServiceConn, cfg.Clients.Payment.Timeout)
	arbitrageClient := client.DemoArbitrage{}

	planRepo := planrepo.NewRepository(db)
	pricingRepo := pricingrepo.NewRepository(db)
	subscriptionRepo := subscriptionrepo.NewRepository(db)
	catalogRepo := catalogrepo.NewRepository(db)
	outboxRepo := outboxrepo.NewRepository(db)

	planService := subscriptionplan.NewService(cfg, l, db, planRepo, authClient)
	pricingService := planpricing.NewService(cfg, l, db, pricingRepo, authClient)
	catalogService := subscriptioncatalog.NewService(cfg, l, catalogRepo, authClient)

	outboxService := eventoutbox.NewService(cfg, l, db, outboxRepo, gatewayClient, catalogService)

	userSubscriptionService := usersubscription.NewService(cfg, l, db, pricingService, catalogService,
		outboxService, subscriptionRepo, authClient, paymentClient, arbitrageClient, gatewayClient)

	subscriptionService := subscription.NewService(planService, pricingService,
		userSubscriptionService, catalogService)

	subscriptionHandler := handler.NewSubscriptionHandler(l, subscriptionService)

	address := net.JoinHostPort(cfg.GRPC.Host, fmt.Sprint(cfg.GRPC.Port))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		panic(err)
	}
	defer listener.Close()

	log.Info("gRPC server is running", slog.String("addr", listener.Addr().String()))

	grpcServer := grpc.NewServer(secret)
	subscriptionv0.RegisterSubscriptionServiceServer(grpcServer, subscriptionHandler)

	go grpcServer.Serve(listener)

	userSubscriptionService.Start(ctx)
	outboxService.Start(ctx)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	sign := <-stop

	log.Info("stopping service", slog.String("signal", sign.String()))

	grpcServer.GracefulStop()

	userSubscriptionService.Stop()
	outboxService.Stop()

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
