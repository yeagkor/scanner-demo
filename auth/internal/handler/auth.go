package handler

import (
	"context"
	"errors"
	"fmt"

	"github.com/yeagkor/scanner-demo/auth/internal/client"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
	"github.com/yeagkor/scanner-demo/auth/internal/service/credentials"
	"github.com/yeagkor/scanner-demo/auth/internal/service/registration"
	"github.com/yeagkor/scanner-demo/auth/internal/service/session"
	"github.com/yeagkor/scanner-demo/auth/internal/service/telegram"
	"github.com/yeagkor/scanner-demo/auth/internal/service/twofa"
	"github.com/yeagkor/scanner-demo/internal/logger"
	"github.com/yeagkor/scanner-demo/protos/gen"
	authv0 "github.com/yeagkor/scanner-demo/protos/gen/go/auth/v0"
	"github.com/yeagkor/scanner-demo/protos/gen/go/authctx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthHandler struct {
	authv0.UnimplementedAuthServiceServer

	log         *logger.Logger
	authService AuthService
}

func NewAuthHandler(log *logger.Logger, authService AuthService) *AuthHandler {
	return &AuthHandler{
		log:         log,
		authService: authService,
	}
}

func (h *AuthHandler) StartRegistration(ctx context.Context, req *authv0.StartRegistrationRequest) (*authv0.StartRegistrationResponse, error) {
	const op = "handler.auth.StartRegistration"

	if err := validateStartRegistrationReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	clientIp, err := h.getAndValidateClientIp(ctx, op)
	if err != nil {
		return nil, err
	}

	registrationId, err := h.authService.StartRegistration(ctx, &registration.StartRegistrationParam{
		ClientIp:      clientIp,
		Email:         req.Email,
		Password:      req.Password,
		ReferralToken: req.ReferralToken,
	})
	if err == nil {
		return &authv0.StartRegistrationResponse{
			RegistrationId: registrationId,
		}, nil
	}

	if errors.Is(err, service.ErrEmailExists) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.AlreadyExists, gen.ErrEmailExists)
	}
	if errors.Is(err, service.ErrInvalidEmail) ||
		errors.Is(err, service.ErrWeakPassword) ||
		errors.Is(err, service.ErrInvalidPassword) {

		message := gen.ErrInvalidEmail
		if errors.Is(err, service.ErrWeakPassword) {
			message = gen.ErrWeakPassword
		} else if errors.Is(err, service.ErrInvalidPassword) {
			message = gen.ErrInvalidPassword
		}

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, message)
	}

	if err := h.checkResourceExhaustedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) ConfirmRegistration(ctx context.Context, req *authv0.ConfirmRegistrationRequest) (*authv0.ConfirmRegistrationResponse, error) {
	const op = "handler.auth.ConfirmRegistration"

	if err := validateConfirmRegistrationReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	clientIp, err := h.getAndValidateClientIp(ctx, op)
	if err != nil {
		return nil, err
	}

	userId, err := h.authService.ConfirmRegistration(ctx, &registration.ConfirmRegistrationParam{
		ClientIp:         clientIp,
		RegistrationId:   req.RegistrationId,
		ConfirmationCode: req.ConfirmationCode,
	})
	if err == nil {
		return &authv0.ConfirmRegistrationResponse{
			UserId: userId,
		}, nil
	}

	if errors.Is(err, service.ErrRegistrationNotFound) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.NotFound, gen.ErrRegistrationNotFound)
	}
	if errors.Is(err, service.ErrInvalidConfirmationCode) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidCode)
	}
	if errors.Is(err, service.ErrConfirmationCodeExpired) ||
		errors.Is(err, service.ErrRegistrationCancelled) ||
		errors.Is(err, service.ErrRegistrationCancelledExpired) ||
		errors.Is(err, service.ErrRegistrationCancelledMaxAttempts) ||
		errors.Is(err, service.ErrRegistrationAlreadyConfirmed) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrCodeExpired
		if errors.Is(err, service.ErrRegistrationCancelled) {
			message = gen.ErrRegistrationCancelled
		} else if errors.Is(err, service.ErrRegistrationCancelledExpired) {
			message = gen.ErrRegistrationCancelledExpired
		} else if errors.Is(err, service.ErrRegistrationCancelledMaxAttempts) {
			message = gen.ErrRegistrationCancelledMaxAttempts
		} else if errors.Is(err, service.ErrRegistrationAlreadyConfirmed) {
			message = gen.ErrRegistrationConfirmed
		}

		return nil, status.Error(codes.FailedPrecondition, message)
	}
	if errors.Is(err, service.ErrUserAlreadyExists) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.AlreadyExists, gen.ErrUserAlreadyExists)
	}

	if err := h.checkResourceExhaustedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) ResendEmailConfirmation(ctx context.Context, req *authv0.ResendEmailConfirmationRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.ResendEmailConfirmation"

	if err := validateResendEmailConfirmationReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	clientIp, err := h.getAndValidateClientIp(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.authService.ResendEmailConfirmation(ctx, req.RegistrationId, clientIp)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if errors.Is(err, service.ErrRegistrationNotFound) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.NotFound, gen.ErrRegistrationNotFound)
	}
	if errors.Is(err, service.ErrRegistrationCancelled) ||
		errors.Is(err, service.ErrRegistrationCancelledExpired) ||
		errors.Is(err, service.ErrRegistrationCancelledMaxAttempts) ||
		errors.Is(err, service.ErrRegistrationAlreadyConfirmed) ||
		errors.Is(err, service.ErrResendLimitExceeded) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrRegistrationCancelled
		if errors.Is(err, service.ErrRegistrationCancelledExpired) {
			message = gen.ErrRegistrationCancelledExpired
		} else if errors.Is(err, service.ErrRegistrationCancelledMaxAttempts) {
			message = gen.ErrRegistrationCancelledMaxAttempts
		} else if errors.Is(err, service.ErrRegistrationAlreadyConfirmed) {
			message = gen.ErrRegistrationConfirmed
		} else if errors.Is(err, service.ErrResendLimitExceeded) {
			message = gen.ErrCodeResendLimitExceeded
		}

		return nil, status.Error(codes.FailedPrecondition, message)
	}

	if err := h.checkResourceExhaustedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) Login(ctx context.Context, req *authv0.LoginRequest) (*authv0.LoginResponse, error) {
	const op = "handler.auth.Login"

	if err := validateLoginReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	clientIp, err := h.getAndValidateClientIp(ctx, op)
	if err != nil {
		return nil, err
	}

	resp, err := h.authService.Login(ctx, &session.LoginParam{
		ClientIp: clientIp,
		Browser:  req.Browser,
		Os:       req.Os,
		Email:    req.Email,
		Password: req.Password,
		TotpCode: req.TotpCode,
	})
	if err == nil {
		return &authv0.LoginResponse{
			AccessToken:       resp.AccessToken,
			RefreshToken:      resp.RefreshToken,
			RevokedSessionIds: resp.RevokedSessionIds,
		}, nil
	}

	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkUnauthenticatedError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkResourceExhaustedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) RefreshTokens(ctx context.Context, req *authv0.RefreshTokensRequest) (*authv0.RefreshTokensResponse, error) {
	const op = "handler.auth.RefreshTokens"

	if err := validateRefreshTokenReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	clientIp, err := h.getAndValidateClientIp(ctx, op)
	if err != nil {
		return nil, err
	}

	resp, err := h.authService.RefreshTokens(ctx, &session.RefreshTokensParam{
		ClientIp:     clientIp,
		Browser:      req.Browser,
		Os:           req.Os,
		RefreshToken: req.RefreshToken,
	})
	if err == nil {
		return &authv0.RefreshTokensResponse{
			AccessToken:    resp.AccessToken,
			RefreshToken:   resp.RefreshToken,
			RevokedTokenId: resp.RevokedTokenId,
		}, nil
	}

	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkUnauthenticatedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) Logout(ctx context.Context, req *authv0.LogoutRequest) (*authv0.LogoutResponse, error) {
	const op = "handler.auth.Logout"

	if err := validateLogoutReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	sessionId, err := h.authService.Logout(ctx, req.RefreshToken)
	if err == nil {
		return &authv0.LogoutResponse{
			SessionId: sessionId,
		}, nil
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) RevokeSession(ctx context.Context, req *authv0.RevokeSessionRequest) (*authv0.RevokeSessionResponse, error) {
	const op = "handler.auth.RevokeSession"

	if err := validateRevokeSessionReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	revokedId, err := h.authService.RevokeSession(ctx, callerId, req.SessionId, req.TotpCode)
	if err == nil {
		return &authv0.RevokeSessionResponse{
			RevokedId: revokedId,
		}, nil
	}

	if err := h.checkUnauthenticatedError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) RevokeSessionByAdmin(ctx context.Context, req *authv0.RevokeSessionByAdminRequest) (*authv0.RevokeSessionResponse, error) {
	const op = "handler.auth.RevokeSessionByAdmin"

	if err := validateRevokeSessionByAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	revokedId, err := h.authService.RevokeSessionByAdmin(ctx, callerId, req.SessionId)
	if err == nil {
		return &authv0.RevokeSessionResponse{
			RevokedId: revokedId,
		}, nil
	}

	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) RevokeUserSessions(ctx context.Context, req *authv0.RevokeUserSessionsRequest) (*authv0.RevokeUserSessionsResponse, error) {
	const op = "handler.auth.RevokeUserSessions"

	if err := validateRevokeUserSessionsReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	revokedIds, err := h.authService.RevokeUserSessions(ctx, callerId, req.RefreshToken, req.RevokeCurrent, req.TotpCode)
	if err == nil {
		return &authv0.RevokeUserSessionsResponse{
			RevokedIds: revokedIds,
		}, nil
	}

	if err := h.checkUnauthenticatedError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) RevokeUserSessionsByAdmin(ctx context.Context, req *authv0.RevokeUserSessionsByAdminRequest) (*authv0.RevokeUserSessionsResponse, error) {
	const op = "handler.auth.RevokeUserSessionsByAdmin"

	if err := validateRevokeUserSessionsByAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	revokedIds, err := h.authService.RevokeUserSessionsByAdmin(ctx, callerId, req.UserId)
	if err == nil {
		return &authv0.RevokeUserSessionsResponse{
			RevokedIds: revokedIds,
		}, nil
	}

	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) GetUserActiveSessions(ctx context.Context, req *authv0.GetUserActiveSessionsRequest) (*authv0.GetUserActiveSessionsResponse, error) {
	const op = "handler.auth.GetUserActiveSessions"

	if err := validateGetUserActiveSessionsReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	sessions, err := h.authService.GetUserActiveSessions(ctx, callerId, req.RefreshToken)
	if err != nil {
		if err := h.checkUnauthenticatedError(op, err); err != nil {
			return nil, err
		}

		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	protoSessions := make([]*authv0.ActiveSessionView, len(sessions))

	for i := range sessions {
		protoSessions[i] = toActiveSession(&sessions[i])
	}

	return &authv0.GetUserActiveSessionsResponse{
		Sessions: protoSessions,
	}, nil
}

func (h *AuthHandler) GetUserActiveSessionsForAdmin(ctx context.Context, req *authv0.GetUserActiveSessionsForAdminRequest) (*authv0.GetUserActiveSessionsForAdminResponse, error) {
	const op = "handler.auth.GetUserActiveSessionsForAdmin"

	if err := validateGetUserActiveSessionsForAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	sessions, err := h.authService.GetUserActiveSessionsForAdmin(ctx, callerId, req.UserId)
	if err != nil {
		if err := h.checkPermissionDeniedError(op, err); err != nil {
			return nil, err
		}
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	protoSessions := make([]*authv0.ActiveSessionView, len(sessions))

	for i := range sessions {
		protoSessions[i] = toActiveSession(&sessions[i])
	}

	return &authv0.GetUserActiveSessionsForAdminResponse{
		Sessions: protoSessions,
	}, nil
}

func (h *AuthHandler) ChangePassword(ctx context.Context, req *authv0.ChangePasswordRequest) (*authv0.ChangePasswordResponse, error) {
	const op = "handler.auth.ChangePassword"

	if err := validateChangePasswordReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	clientIp, err := h.getAndValidateClientIp(ctx, op)
	if err != nil {
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	resp, err := h.authService.ChangePassword(ctx, &credentials.ChangePasswordParam{
		ClientIp:    clientIp,
		Browser:     req.Browser,
		Os:          req.Os,
		UserId:      callerId,
		OldPassword: req.OldPassword,
		NewPassword: req.NewPassword,
		TotpCode:    req.TotpCode,
	})
	if err == nil {
		return &authv0.ChangePasswordResponse{
			AccessToken:  resp.AccessToken,
			RefreshToken: resp.RefreshToken,
			RevokedIds:   resp.RevokedIds,
		}, nil
	}

	if errors.Is(err, service.ErrInvalidOldPassword) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Unauthenticated, gen.ErrInvalidOldPassword)
	}

	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkUnauthenticatedError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkGRPCError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) RequestPasswordReset(ctx context.Context, req *authv0.RequestPasswordResetRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.RequestPasswordReset"

	if err := validateRequestPasswordResetReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err := h.authService.RequestPasswordReset(ctx, req.Email)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	return &emptypb.Empty{}, nil
}

func (h *AuthHandler) VerifyResetToken(ctx context.Context, req *authv0.VerifyResetTokenRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.VerifyResetToken"

	if err := validateVerifyResetTokenReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err := h.authService.VerifyResetToken(ctx, req.Token)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if errors.Is(err, service.ErrInvalidToken) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidResetToken)
	}
	if errors.Is(err, service.ErrResetNotFound) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.NotFound, gen.ErrResetNotFound)
	}
	if errors.Is(err, service.ErrResetExpired) ||
		errors.Is(err, service.ErrRegistrationAlreadyConfirmed) ||
		errors.Is(err, service.ErrRegistrationCancelled) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrResetExpired
		if errors.Is(err, service.ErrRegistrationAlreadyConfirmed) {
			message = gen.ErrResetConfirmed
		} else if errors.Is(err, service.ErrRegistrationCancelled) {
			message = gen.ErrResetCancelled
		}

		return nil, status.Error(codes.FailedPrecondition, message)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) ResetPassword(ctx context.Context, req *authv0.ResetPasswordRequest) (*authv0.ResetPasswordResponse, error) {
	const op = "handler.auth.ResetPassword"

	if err := validateResetPasswordReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	revokedIds, err := h.authService.ResetPassword(ctx, req.Token, req.NewPassword)
	if err == nil {
		return &authv0.ResetPasswordResponse{
			RevokedIds: revokedIds,
		}, nil
	}

	if errors.Is(err, service.ErrResetNotFound) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.NotFound, gen.ErrResetNotFound)
	}
	if errors.Is(err, service.ErrInvalidToken) ||
		errors.Is(err, service.ErrInvalidPassword) ||
		errors.Is(err, service.ErrWeakPassword) ||
		errors.Is(err, service.ErrPasswordSameAsOld) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrInvalidResetToken
		if errors.Is(err, service.ErrInvalidPassword) {
			message = gen.ErrInvalidPassword
		} else if errors.Is(err, service.ErrWeakPassword) {
			message = gen.ErrWeakPassword
		} else if errors.Is(err, service.ErrPasswordSameAsOld) {
			message = gen.ErrNewPasswordSameAsOld
		}

		return nil, status.Error(codes.InvalidArgument, message)
	}
	if errors.Is(err, service.ErrResetExpired) ||
		errors.Is(err, service.ErrRegistrationAlreadyConfirmed) ||
		errors.Is(err, service.ErrRegistrationCancelled) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrResetExpired
		if errors.Is(err, service.ErrRegistrationAlreadyConfirmed) {
			message = gen.ErrResetConfirmed
		} else if errors.Is(err, service.ErrRegistrationCancelled) {
			message = gen.ErrResetCancelled
		}

		return nil, status.Error(codes.FailedPrecondition, message)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) StartEnableTotp(ctx context.Context, req *authv0.StartEnableTotpRequest) (*authv0.StartEnableTotpResponse, error) {
	const op = "handler.auth.StartEnableTotp"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	resp, err := h.authService.StartEnableTotp(ctx, callerId)
	if err == nil {
		return &authv0.StartEnableTotpResponse{
			EnablingId: resp.EnablingId,
			TotpSecret: resp.TotpSecret,
			TotpUrl:    resp.TotpURL,
		}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) ConfirmEnableTotp(ctx context.Context, req *authv0.ConfirmEnableTotpRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.ConfirmEnableTotp"

	if err := validateConfirmEnableTotpReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.authService.ConfirmEnableTotp(ctx, &twofa.ConfirmEnableTotpParam{
		EnablingId:       req.EnablingId,
		UserId:           callerId,
		ConfirmationCode: req.ConfirmationCode,
		TotpCode:         req.TotpCode,
	})
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) ResendEnableTotpCode(ctx context.Context, req *authv0.ResendEnableTotpCodeRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.ResendEnableTotpCode"

	if err := validateResendEnableTotpCodeReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.authService.ResendEnableTotpCode(ctx, callerId, req.EnablingId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkResourceExhaustedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) StartDisableTotp(ctx context.Context, req *authv0.StartDisableTotpRequest) (*authv0.StartDisableTotpResponse, error) {
	const op = "handler.auth.StartDisableTotp"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	disablingId, err := h.authService.StartDisableTotp(ctx, callerId)
	if err == nil {
		return &authv0.StartDisableTotpResponse{
			DisablingId: disablingId,
		}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) ConfirmDisableTotp(ctx context.Context, req *authv0.ConfirmDisableTotpRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.ConfirmDisableTotp"

	if err := validateConfirmDisableTotpReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.authService.ConfirmDisableTotp(ctx, &twofa.ConfirmDisableTotpParam{
		DisablingId:      req.DisablingId,
		UserId:           callerId,
		ConfirmationCode: req.ConfirmationCode,
		TotpCode:         req.TotpCode,
	})
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkInvalidArgumentError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) ResendDisableTotpCode(ctx context.Context, req *authv0.ResendDisableTotpCodeRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.ResendDisableTotpCode"

	if err := validateResendDisableTotpCodeReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.authService.ResendDisableTotpCode(ctx, callerId, req.DisablingId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkResourceExhaustedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) DisableTotpByAdmin(ctx context.Context, req *authv0.DisableTotpByAdminRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.DisableTotpByAdmin"

	if err := validateDisableTotpByAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.authService.DisableTotpByAdmin(ctx, callerId, req.UserId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) ValidateTotpCode(ctx context.Context, req *authv0.ValidateTotpCodeRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.ValidateTotpCode"

	if err := validateValidateTotpCodeReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err := h.authService.ValidateTotpCodeForUser(ctx, req.UserId, req.TotpCode)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkUnauthenticatedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) StartTelegramLink(ctx context.Context, req *authv0.StartTelegramLinkRequest) (*authv0.StartTelegramLinkResponse, error) {
	const op = "handler.auth.StartTelegramLink"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	if err := validateStartTelegramLinkReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	linkToken, err := h.authService.StartTelegramLink(ctx, callerId, req.TotpCode)
	if err == nil {
		return &authv0.StartTelegramLinkResponse{
			LinkToken: linkToken,
		}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkUnauthenticatedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) ConfirmTelegramLink(ctx context.Context, req *authv0.ConfirmTelegramLinkRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.ConfirmTelegramLink"

	if err := validateConfirmTelegramLinkReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err := h.authService.ConfirmTelegramLink(ctx, &telegram.ConfirmTelegramLinkParam{
		LinkToken:        req.LinkToken,
		TelegramUserId:   req.TelegramUserId,
		TelegramChatId:   req.TelegramChatId,
		TelegramUsername: req.TelegramUsername,
	})
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if errors.Is(err, service.ErrInvalidToken) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidLinkToken)
	}
	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkAlreadyExistsError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) UnlinkTelegramByUserId(ctx context.Context, req *authv0.UnlinkTelegramByUserIdRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.UnlinkTelegramByUserId"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	if err := validateUnlinkTelegramByUserIdReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	err = h.authService.UnlinkTelegramByUserId(ctx, callerId, req.TotpCode)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkUnauthenticatedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) UnlinkTelegramByTelegramUserId(ctx context.Context, req *authv0.UnlinkTelegramByTelegramUserIdRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.UnlinkTelegramByTelegramUserId"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.authService.UnlinkTelegramByTelegramUserId(ctx, callerId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) UnlinkTelegramByAdmin(ctx context.Context, req *authv0.UnlinkTelegramByAdminRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.UnlinkTelegramByAdmin"

	if err := validateUnlinkTelegramByAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	err = h.authService.UnlinkTelegramByAdmin(ctx, callerId, req.UserId)
	if err == nil {
		return &emptypb.Empty{}, nil
	}

	if err := h.checkNotFoundError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkFailedPreconditionError(op, err); err != nil {
		return nil, err
	}
	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) GetTelegramLinked(ctx context.Context, req *authv0.GetTelegramLinkedRequest) (*authv0.GetTelegramLinkedResponse, error) {
	const op = "handler.auth.GetTelegramLinked"

	users, err := h.authService.GetTelegramLinked(ctx)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	respUsers := make([]*authv0.UserWithTelegramLink, len(users))
	for i, user := range users {
		respUsers[i] = toUserWithTelegramLink(user)
	}

	return &authv0.GetTelegramLinkedResponse{
		Users: respUsers,
	}, nil
}

func (h *AuthHandler) OnTelegramUsernameChanged(ctx context.Context, req *authv0.OnTelegramUsernameChangedRequest) (*emptypb.Empty, error) {
	const op = "handler.auth.OnTelegramUsernameChanged"

	users := make([]*telegram.UserWithTelegramLink, len(req.Users))
	for i, user := range req.Users {
		users[i] = &telegram.UserWithTelegramLink{
			UserId:           user.UserId,
			TelegramUserId:   user.TelegramUserId,
			TelegramChatId:   user.TelegramChatId,
			TelegramUsername: user.TelegramUsername,
		}
	}

	if err := h.authService.OnTelegramUsernamesUpdated(ctx, users); err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	return &emptypb.Empty{}, nil
}

func (h *AuthHandler) GetUserProfile(ctx context.Context, req *authv0.GetUserProfileRequest) (*authv0.GetUserProfileResponse, error) {
	const op = "handler.auth.GetUserProfile"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	user, err := h.authService.GetUserById(ctx, callerId)
	if err == nil {
		return &authv0.GetUserProfileResponse{
			UserId:           user.UserId,
			Email:            user.Email,
			TelegramLinked:   user.TelegramLinked,
			TelegramUserId:   user.TelegramUserId,
			TelegramChatId:   user.TelegramChatId,
			TelegramUsername: user.TelegramUsername,
			TotpEnabled:      user.TotpEnabled,
			IsAdmin:          user.IsAdmin,
			CreatedAt:        timestamppb.New(user.CreatedAt),
			UpdatedAt:        timestamppb.New(user.UpdatedAt),
		}, nil
	}

	if errors.Is(err, service.ErrUserNotFound) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.NotFound, gen.ErrUserNotFound)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) GetUserByEmailForAdmin(ctx context.Context, req *authv0.GetUserByEmailRequest) (*authv0.GetUserByEmailResponse, error) {
	const op = "handler.auth.GetUserByEmailForAdmin"

	if err := validateGetUserByEmailReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	user, err := h.authService.GetUserByEmailForAdmin(ctx, req.Email, callerId)
	if err == nil {
		return toGetUserByEmailResponse(user), nil
	}

	if errors.Is(err, service.ErrInvalidEmail) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidEmail)
	}
	if errors.Is(err, service.ErrUserNotFound) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.NotFound, gen.ErrUserNotFound)
	}
	if errors.Is(err, service.ErrNotAdmin) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.PermissionDenied, gen.ErrNotAdmin)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) GetUserByEmail(ctx context.Context, req *authv0.GetUserByEmailRequest) (*authv0.GetUserByEmailResponse, error) {
	const op = "handler.auth.GetUserByEmail"

	if err := validateGetUserByEmailReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	user, err := h.authService.GetUserByEmail(ctx, req.Email)
	if err == nil {
		return toGetUserByEmailResponse(user), nil
	}

	if errors.Is(err, service.ErrInvalidEmail) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.InvalidArgument, gen.ErrInvalidEmail)
	}
	if errors.Is(err, service.ErrUserNotFound) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.NotFound, gen.ErrUserNotFound)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) GetReferrerId(ctx context.Context, req *authv0.GetReferrerIdRequest) (*authv0.GetReferrerIdResponse, error) {
	const op = "handler.auth.GetReferrerId"

	if err := validateGetReferrerIdReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	referrerId, err := h.authService.GetReferrerId(ctx, req.UserId)
	if err == nil {
		return &authv0.GetReferrerIdResponse{
			ReferrerId: referrerId,
		}, nil
	}

	if errors.Is(err, service.ErrUserNotFound) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.NotFound, gen.ErrUserNotFound)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) GetUserReferralsCount(ctx context.Context, req *authv0.GetUserReferralsCountRequest) (*authv0.GetUserReferralsCountResponse, error) {
	const op = "handler.auth.GetUserReferralsCount"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	count, err := h.authService.GetUserReferralsCount(ctx, callerId)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.Internal, gen.ErrInternal)
	}

	return &authv0.GetUserReferralsCountResponse{
		Count: count,
	}, nil
}

func (h *AuthHandler) GetUsersCountForAdmin(ctx context.Context, req *authv0.GetUsersCountForAdminRequest) (*authv0.GetUsersCountForAdminResponse, error) {
	const op = "handler.auth.GetUsersCountForAdmin"

	callerId, err := h.getAndValidateCallerId(ctx, op)
	if err != nil {
		return nil, err
	}

	count, err := h.authService.GetUsersCountForAdmin(ctx, callerId)
	if err == nil {
		return &authv0.GetUsersCountForAdminResponse{
			Count: count,
		}, nil
	}

	if err := h.checkPermissionDeniedError(op, err); err != nil {
		return nil, err
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) IsAdmin(ctx context.Context, req *authv0.IsAdminRequest) (*authv0.IsAdminResponse, error) {
	const op = "handler.auth.IsAdmin"

	if err := validateIsAdminReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	isAdmin, err := h.authService.IsAdmin(ctx, req.UserId)
	if err == nil {
		return &authv0.IsAdminResponse{
			IsAdmin: isAdmin,
		}, nil
	}

	if errors.Is(err, service.ErrUserNotFound) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))
		return nil, status.Error(codes.NotFound, gen.ErrUserNotFound)
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) EnforceSessionsLimit(ctx context.Context, req *authv0.EnforceSessionsLimitRequest) (*authv0.EnforceSessionsLimitResponse, error) {
	const op = "handler.auth.EnforceSessionsLimit"

	if err := validateEnforceSessionsLimitReq(req); err != nil {
		h.log.Warn(fmt.Sprintf("%s: validation failed: %v", op, err))
		return nil, err
	}

	var maxSessions *int
	if req.MaxSessions != nil {
		maxSessionsInt := int(*req.MaxSessions)
		maxSessions = &maxSessionsInt
	}

	revokedIds, err := h.authService.EnforceSessionsLimit(ctx, req.UserId, maxSessions)
	if err == nil {
		return &authv0.EnforceSessionsLimitResponse{
			RevokedIds: revokedIds,
		}, nil
	}

	h.log.Error(fmt.Sprintf("%s: %v", op, err))
	return nil, status.Error(codes.Internal, gen.ErrInternal)
}

func (h *AuthHandler) getAndValidateCallerId(ctx context.Context, op string) (int64, error) {
	callerId, err := authctx.GetCallerId(ctx)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return 0, status.Error(codes.Unauthenticated, err.Error())
	}

	if callerId <= 0 {
		h.log.Error(fmt.Sprintf("%s: validate failed: %v", op, gen.ErrInvalidCallerId))
		return 0, status.Error(codes.InvalidArgument, gen.ErrInvalidCallerId)
	}

	return callerId, nil
}

func (h *AuthHandler) getAndValidateClientIp(ctx context.Context, op string) (string, error) {
	clientIp, err := authctx.GetClientIp(ctx)
	if err != nil {
		h.log.Error(fmt.Sprintf("%s: %v", op, err))
		return "", status.Error(codes.Unauthenticated, err.Error())
	}

	if clientIp == "" {
		h.log.Error(fmt.Sprintf("%s: validation failed: %s", op, gen.ErrInvalidClientIp))
		return "", status.Error(codes.InvalidArgument, gen.ErrInvalidClientIp)
	}

	return clientIp, nil
}

func (h *AuthHandler) checkInvalidArgumentError(op string, err error) error {
	if errors.Is(err, service.ErrInvalidConfirmationCode) ||
		errors.Is(err, service.ErrInvalidTotpCode) ||
		errors.Is(err, service.ErrWeakPassword) ||
		errors.Is(err, service.ErrInvalidPassword) ||
		errors.Is(err, service.ErrPasswordSameAsOld) ||
		errors.Is(err, service.ErrInvalidBrowser) ||
		errors.Is(err, service.ErrInvalidOs) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrInvalidCode
		if errors.Is(err, service.ErrInvalidTotpCode) {
			message = gen.ErrInvalidTotpCode
		} else if errors.Is(err, service.ErrWeakPassword) {
			message = gen.ErrWeakPassword
		} else if errors.Is(err, service.ErrInvalidPassword) {
			message = gen.ErrInvalidPassword
		} else if errors.Is(err, service.ErrPasswordSameAsOld) {
			message = gen.ErrNewPasswordSameAsOld
		} else if errors.Is(err, service.ErrInvalidBrowser) {
			message = gen.ErrInvalidBrowser
		} else if errors.Is(err, service.ErrInvalidOs) {
			message = gen.ErrInvalidOs
		}

		return status.Error(codes.InvalidArgument, message)
	}

	return nil
}

func (h *AuthHandler) checkNotFoundError(op string, err error) error {
	if errors.Is(err, service.ErrUserNotFound) ||
		errors.Is(err, service.ErrTotpEnablingNotFound) ||
		errors.Is(err, service.ErrTotpDisablingNotFound) ||
		errors.Is(err, service.ErrTelegramLinkNotFound) ||
		errors.Is(err, service.ErrSessionNotFound) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrUserNotFound
		if errors.Is(err, service.ErrTotpEnablingNotFound) {
			message = gen.ErrTotpEnablingNotFound
		} else if errors.Is(err, service.ErrTotpDisablingNotFound) {
			message = gen.ErrTotpDisablingNotFound
		} else if errors.Is(err, service.ErrTelegramLinkNotFound) {
			message = gen.ErrTelegramLinkNotFound
		} else if errors.Is(err, service.ErrSessionNotFound) {
			message = gen.ErrSessionNotFound
		}

		return status.Error(codes.NotFound, message)
	}

	return nil
}

func (h *AuthHandler) checkFailedPreconditionError(op string, err error) error {
	if errors.Is(err, service.ErrTotpAlreadyEnabled) ||
		errors.Is(err, service.ErrTotpEnablingConfirmed) ||
		errors.Is(err, service.ErrTotpEnablingCancelled) ||
		errors.Is(err, service.ErrTotpEnablingCancelledExpired) ||
		errors.Is(err, service.ErrTotpEnablingCancelledMaxAttempts) ||
		errors.Is(err, service.ErrTotpNotEnabled) ||
		errors.Is(err, service.ErrTotpDisablingConfirmed) ||
		errors.Is(err, service.ErrTotpDisablingCancelled) ||
		errors.Is(err, service.ErrTotpDisablingCancelledExpired) ||
		errors.Is(err, service.ErrTotpDisablingCancelledMaxAttempts) ||
		errors.Is(err, service.ErrConfirmationCodeExpired) ||
		errors.Is(err, service.ErrResendLimitExceeded) ||
		errors.Is(err, service.ErrTelegramAlreadyLinked) ||
		errors.Is(err, service.ErrTelegramLinkConfirmed) ||
		errors.Is(err, service.ErrTelegramLinkCancelled) ||
		errors.Is(err, service.ErrTelegramLinkExpired) ||
		errors.Is(err, service.ErrHasActivePendingTelegramLink) ||
		errors.Is(err, service.ErrTelegramNotLinked) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrTotpAlreadyEnabled
		if errors.Is(err, service.ErrTotpEnablingConfirmed) {
			message = gen.ErrTotpEnablingConfirmed
		} else if errors.Is(err, service.ErrTotpEnablingCancelled) {
			message = gen.ErrTotpEnablingCancelled
		} else if errors.Is(err, service.ErrTotpEnablingCancelledExpired) {
			message = gen.ErrTotpEnablingCancelledExpired
		} else if errors.Is(err, service.ErrTotpEnablingCancelledMaxAttempts) {
			message = gen.ErrTotpEnablingCancelledMaxAttempts
		} else if errors.Is(err, service.ErrTotpNotEnabled) {
			message = gen.ErrTotpNotEnabled
		} else if errors.Is(err, service.ErrTotpDisablingConfirmed) {
			message = gen.ErrTotpDisablingConfirmed
		} else if errors.Is(err, service.ErrTotpDisablingCancelled) {
			message = gen.ErrTotpDisablingCancelled
		} else if errors.Is(err, service.ErrTotpDisablingCancelledExpired) {
			message = gen.ErrTotpDisablingCancelledExpired
		} else if errors.Is(err, service.ErrTotpDisablingCancelledMaxAttempts) {
			message = gen.ErrTotpDisablingCancelledMaxAttempts
		} else if errors.Is(err, service.ErrConfirmationCodeExpired) {
			message = gen.ErrCodeExpired
		} else if errors.Is(err, service.ErrResendLimitExceeded) {
			message = gen.ErrCodeResendLimitExceeded
		} else if errors.Is(err, service.ErrTelegramAlreadyLinked) {
			message = gen.ErrTelegramAlreadyLinked
		} else if errors.Is(err, service.ErrTelegramLinkConfirmed) {
			message = gen.ErrTelegramLinkConfirmed
		} else if errors.Is(err, service.ErrTelegramLinkCancelled) {
			message = gen.ErrTelegramLinkCancelled
		} else if errors.Is(err, service.ErrTelegramLinkExpired) {
			message = gen.ErrTelegramLinkExpired
		} else if errors.Is(err, service.ErrHasActivePendingTelegramLink) {
			message = gen.ErrHasActivePendingTelegramLink
		} else if errors.Is(err, service.ErrTelegramNotLinked) {
			message = gen.ErrTelegramNotLinked
		}

		return status.Error(codes.FailedPrecondition, message)
	}

	return nil
}

func (h *AuthHandler) checkUnauthenticatedError(op string, err error) error {
	if errors.Is(err, service.ErrInvalidCredentials) ||
		errors.Is(err, service.ErrTotpCodeRequired) ||
		errors.Is(err, service.ErrInvalidTotpCode) ||
		errors.Is(err, service.ErrTokenNotFound) ||
		errors.Is(err, service.ErrTokenExpired) ||
		errors.Is(err, service.ErrInvalidToken) ||
		errors.Is(err, service.ErrTokenRevoked) ||
		errors.Is(err, service.ErrTokenRevokedExpired) ||
		errors.Is(err, service.ErrTokenRevokedRefreshed) ||
		errors.Is(err, service.ErrTokenRevokedLogout) ||
		errors.Is(err, service.ErrTokenRevokedPasswordChanged) ||
		errors.Is(err, service.ErrTokenRevokedSessionsLimit) ||
		errors.Is(err, service.ErrTokenRevokedByUser) ||
		errors.Is(err, service.ErrTokenRevokedByAdmin) {

		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrInvalidCredentials
		if errors.Is(err, service.ErrTotpCodeRequired) {
			message = gen.ErrTotpCodeRequired
		} else if errors.Is(err, service.ErrInvalidTotpCode) {
			message = gen.ErrInvalidTotpCode
		} else if errors.Is(err, service.ErrTokenNotFound) {
			message = gen.ErrRefreshTokenNotFound
		} else if errors.Is(err, service.ErrTokenExpired) {
			message = gen.ErrRefreshTokenExpired
		} else if errors.Is(err, service.ErrInvalidToken) {
			message = gen.ErrInvalidRefreshToken
		} else if errors.Is(err, service.ErrTokenRevoked) {
			message = gen.ErrRefreshTokenRevoked
		} else if errors.Is(err, service.ErrTokenRevokedExpired) {
			message = gen.ErrRefreshTokenRevokedExpired
		} else if errors.Is(err, service.ErrTokenRevokedRefreshed) {
			message = gen.ErrRefreshTokenRevokedRefreshed
		} else if errors.Is(err, service.ErrTokenRevokedLogout) {
			message = gen.ErrRefreshTokenRevokedLogout
		} else if errors.Is(err, service.ErrTokenRevokedPasswordChanged) {
			message = gen.ErrRefreshTokenRevokedPasswordChanged
		} else if errors.Is(err, service.ErrTokenRevokedSessionsLimit) {
			message = gen.ErrRefreshTokenRevokedSessionsLimit
		} else if errors.Is(err, service.ErrTokenRevokedByUser) {
			message = gen.ErrRefreshTokenRevokedByUser
		} else if errors.Is(err, service.ErrTokenRevokedByAdmin) {
			message = gen.ErrRefreshTokenRevokedByAdmin
		}

		return status.Error(codes.Unauthenticated, message)
	}

	return nil
}

func (h *AuthHandler) checkPermissionDeniedError(op string, err error) error {
	if errors.Is(err, service.ErrTotpEnablingAccessDenied) ||
		errors.Is(err, service.ErrTotpDisablingAccessDenied) ||
		errors.Is(err, service.ErrSessionAccessDenied) ||
		errors.Is(err, service.ErrNotAdmin) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrTotpEnablingAccessDenied
		if errors.Is(err, service.ErrTotpDisablingAccessDenied) {
			message = gen.ErrTotpDisablingAccessDenied
		} else if errors.Is(err, service.ErrSessionAccessDenied) {
			message = gen.ErrSessionAccessDenied
		} else if errors.Is(err, service.ErrNotAdmin) {
			message = gen.ErrNotAdmin
		}

		return status.Error(codes.PermissionDenied, message)
	}

	return nil
}

func (h *AuthHandler) checkResourceExhaustedError(op string, err error) error {
	if errors.Is(err, service.ErrResendTooFrequent) ||
		errors.Is(err, service.ErrBannedByIp) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrCodeResendTooFrequent
		if errors.Is(err, service.ErrBannedByIp) {
			message = gen.ErrBannedByIp
		}

		return status.Error(codes.ResourceExhausted, message)
	}

	return nil
}

func (h *AuthHandler) checkAlreadyExistsError(op string, err error) error {
	if errors.Is(err, service.ErrTelegramUserIdAlreadyExists) ||
		errors.Is(err, service.ErrTelegramChatIdAlreadyExists) {
		h.log.Warn(fmt.Sprintf("%s: %v", op, err))

		message := gen.ErrTelegramUserIdAlreadyExists
		if errors.Is(err, service.ErrTelegramChatIdAlreadyExists) {
			message = gen.ErrTelegramChatIdAlreadyExists
		}

		return status.Error(codes.AlreadyExists, message)
	}

	return nil
}

func (h *AuthHandler) checkGRPCError(op string, err error) error {
	var grpcError client.GRPCError
	if errors.As(err, &grpcError) {
		if grpcError.Code == codes.Internal {
			h.log.Error(fmt.Sprintf("%s: %s", op, grpcError.Message))
		} else {
			h.log.Warn(fmt.Sprintf("%s: %s", op, grpcError.Message))
		}

		return status.Error(grpcError.Code, grpcError.Message)
	}

	return nil
}
