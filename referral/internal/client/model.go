package client

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GRPCError struct {
	Code    codes.Code
	Message string
}

func (e GRPCError) Error() string {
	return e.Message
}

func makeGRPCError(err error) error {
	stErr, ok := status.FromError(err)
	if !ok {
		return err
	}

	return GRPCError{
		Code:    stErr.Code(),
		Message: stErr.Message(),
	}
}
