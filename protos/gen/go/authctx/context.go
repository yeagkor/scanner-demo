package authctx

import (
	"context"
	"errors"
	"strconv"

	"google.golang.org/grpc/metadata"
)

const (
	CallerIdKey = "x-caller-id"
	ClientIpKey = "x-client-ip"
)

var (
	ErrCallerIdNotFound = errors.New("CALLER_ID_NOT_FOUND")
	ErrClientIpNotFound = errors.New("CLIENT_IP_NOT_FOUND")
)

func PutCallerId(ctx context.Context, callerId int64) context.Context {
	md := metadata.Pairs(CallerIdKey, strconv.FormatInt(callerId, 10))

	return metadata.NewOutgoingContext(ctx, md)
}

func PutClientIp(ctx context.Context, clientIp string) context.Context {
	md := metadata.Pairs(ClientIpKey, clientIp)

	return metadata.NewOutgoingContext(ctx, md)
}

func PutCallerIdAndIp(ctx context.Context, callerId int64, clientIp string) context.Context {
	md := metadata.Pairs(
		CallerIdKey, strconv.FormatInt(callerId, 10),
		ClientIpKey, clientIp,
	)

	return metadata.NewOutgoingContext(ctx, md)
}

func GetCallerId(ctx context.Context) (int64, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return 0, ErrCallerIdNotFound
	}

	values := md.Get(CallerIdKey)
	if len(values) == 0 {
		return 0, ErrCallerIdNotFound
	}

	callerId, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil {
		return 0, ErrCallerIdNotFound
	}

	return callerId, nil
}

func GetClientIp(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", ErrClientIpNotFound
	}

	values := md.Get(ClientIpKey)
	if len(values) == 0 {
		return "", ErrClientIpNotFound
	}

	return values[0], nil
}
