package grpc

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	InternalSecretHeader = "x-internal-secret"

	MaxRecvMsgSize = 1024 * 1024 * 4
	MaxSendMsgSize = 1024 * 1024 * 4
)

func NewServer(secret string) *grpc.Server {
	return grpc.NewServer(
		grpc.MaxRecvMsgSize(MaxRecvMsgSize),
		grpc.MaxSendMsgSize(MaxSendMsgSize),
		grpc.KeepaliveParams(keepalive.ServerParameters{
			MaxConnectionIdle: 5 * time.Minute,

			// be torn down every 10m (GOAWAY max_age causes noisy reconnects).
			Time:    2 * time.Minute,
			Timeout: 20 * time.Second,
		}),
		grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             30 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.ChainUnaryInterceptor(
			recoveryInterceptor(),
			internalAuthInterceptor(secret),
		),
	)
}

func internalAuthInterceptor(secret string) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Errorf(codes.Unauthenticated, "METADATA_IS_REQUIRED")
		}

		values := md.Get(InternalSecretHeader)
		if len(values) == 0 {
			return nil, status.Errorf(codes.Unauthenticated, "INTERNAL_SECRET_IS_REQUIRED")
		}

		if values[0] != secret {
			return nil, status.Errorf(codes.Unauthenticated, "INVALID_INTERNAL_SECRET")
		}

		return handler(ctx, req)
	}
}

func recoveryInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				err = status.Errorf(codes.Internal, "panic recovered: %v", r)
			}
		}()
		return handler(ctx, req)
	}
}

func internalAuthDialOption(secret string) grpc.DialOption {
	return grpc.WithUnaryInterceptor(
		func(ctx context.Context, method string, req, reply any,
			cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {

			ctx = metadata.AppendToOutgoingContext(ctx, InternalSecretHeader, secret)
			return invoker(ctx, method, req, reply, cc, opts...)
		},
	)
}

func MustConnectToService(address, secret string) *grpc.ClientConn {
	conn, err := grpc.NewClient(
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		internalAuthDialOption(secret),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                1 * time.Minute,
			Timeout:             20 * time.Second,
			PermitWithoutStream: true,
		}),
	)
	if err != nil {
		panic(err)
	}

	return conn
}
