package handler

import (
	"context"

	"github.com/yeagkor/scanner-demo/auth/internal/service/credentials"
	"github.com/yeagkor/scanner-demo/auth/internal/service/registration"
	"github.com/yeagkor/scanner-demo/auth/internal/service/session"
	"github.com/yeagkor/scanner-demo/auth/internal/service/telegram"
	"github.com/yeagkor/scanner-demo/auth/internal/service/twofa"
	userservice "github.com/yeagkor/scanner-demo/auth/internal/service/user"
	"github.com/yeagkor/scanner-demo/protos/gen"
	authv0 "github.com/yeagkor/scanner-demo/protos/gen/go/auth/v0"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AuthService interface {
	StartRegistration(ctx context.Context, param *registration.StartRegistrationParam) (int64, error)
	ConfirmRegistration(ctx context.Context, param *registration.ConfirmRegistrationParam) (int64, error)
	ResendEmailConfirmation(ctx context.Context, registrationId int64, clientIp string) error

	Login(ctx context.Context, param *session.LoginParam) (*session.LoginResp, error)
	RefreshTokens(ctx context.Context, param *session.RefreshTokensParam) (*session.RefreshTokensResp, error)
	Logout(ctx context.Context, refreshToken string) (*int64, error)
	RevokeSession(ctx context.Context, userId, sessionId int64, totpCode *string) (int64, error)
	RevokeSessionByAdmin(ctx context.Context, callerId, sessionId int64) (int64, error)
	RevokeUserSessions(ctx context.Context, userId int64, refreshToken string, revokeCurrent bool, totpCode *string) ([]int64, error)
	RevokeUserSessionsByAdmin(ctx context.Context, callerId, userId int64) ([]int64, error)
	GetUserActiveSessions(ctx context.Context, userId int64, refreshToken string) ([]session.ActiveSessionView, error)
	GetUserActiveSessionsForAdmin(ctx context.Context, callerId, userId int64) ([]session.ActiveSessionView, error)
	EnforceSessionsLimit(ctx context.Context, userId int64, maxSessionsReq *int) ([]int64, error)

	ChangePassword(ctx context.Context, param *credentials.ChangePasswordParam) (*credentials.ChangePasswordResp, error)
	RequestPasswordReset(ctx context.Context, email string) error
	VerifyResetToken(ctx context.Context, token string) error
	ResetPassword(ctx context.Context, token string, newPassword string) ([]int64, error)

	StartEnableTotp(ctx context.Context, userId int64) (*twofa.StartEnableTotpResp, error)
	ConfirmEnableTotp(ctx context.Context, param *twofa.ConfirmEnableTotpParam) error
	ResendEnableTotpCode(ctx context.Context, userId, enablingId int64) error
	StartDisableTotp(ctx context.Context, userId int64) (int64, error)
	ConfirmDisableTotp(ctx context.Context, param *twofa.ConfirmDisableTotpParam) error
	ResendDisableTotpCode(ctx context.Context, userId, disablingId int64) error
	DisableTotpByAdmin(ctx context.Context, callerId, userId int64) error
	ValidateTotpCodeForUser(ctx context.Context, userId int64, totpCode *string) error

	StartTelegramLink(ctx context.Context, userId int64, totpCode *string) (string, error)
	ConfirmTelegramLink(ctx context.Context, param *telegram.ConfirmTelegramLinkParam) error
	UnlinkTelegramByUserId(ctx context.Context, userId int64, totpCode *string) error
	UnlinkTelegramByTelegramUserId(ctx context.Context, telegramUserId int64) error
	UnlinkTelegramByAdmin(ctx context.Context, callerId, userId int64) error
	GetTelegramLinked(ctx context.Context) ([]*telegram.UserWithTelegramLink, error)
	OnTelegramUsernamesUpdated(ctx context.Context, users []*telegram.UserWithTelegramLink) error

	GetUserById(ctx context.Context, userId int64) (*userservice.UserView, error)
	GetUserByEmailForAdmin(ctx context.Context, email string, calledId int64) (*userservice.UserView, error)
	GetUserByEmail(ctx context.Context, email string) (*userservice.UserView, error)
	GetReferrerId(ctx context.Context, userId int64) (*int64, error)
	GetUserReferralsCount(ctx context.Context, userId int64) (int32, error)
	GetUsersCountForAdmin(ctx context.Context, callerId int64) (int64, error)
	IsAdmin(ctx context.Context, userId int64) (bool, error)
}

func validateStartRegistrationReq(req *authv0.StartRegistrationRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.Email == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidEmail)
	}
	if req.Password == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPassword)
	}
	if req.ReferralToken != nil {
		if *req.ReferralToken == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidReferralToken)
		}
	}

	return nil
}

func validateConfirmRegistrationReq(req *authv0.ConfirmRegistrationRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.ConfirmationCode == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidCode)
	}

	return nil
}

func validateResendEmailConfirmationReq(req *authv0.ResendEmailConfirmationRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	return nil
}

func validateLoginReq(req *authv0.LoginRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.Email == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidEmail)
	}
	if req.Password == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidPassword)
	}
	if req.TotpCode != nil {
		if *req.TotpCode == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidTotpCode)
		}
	}
	if req.Browser == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidBrowser)
	}
	if req.Os == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidOs)
	}

	return nil
}

func validateRefreshTokenReq(req *authv0.RefreshTokensRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.RefreshToken == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidRefreshToken)
	}
	if req.Browser == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidBrowser)
	}
	if req.Os == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidOs)
	}

	return nil
}

func validateLogoutReq(req *authv0.LogoutRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.RefreshToken == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidRefreshToken)
	}

	return nil
}

func validateRevokeSessionReq(req *authv0.RevokeSessionRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.SessionId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidSessionId)
	}
	if req.TotpCode != nil {
		if *req.TotpCode == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidTotpCode)
		}
	}

	return nil
}

func validateRevokeSessionByAdminReq(req *authv0.RevokeSessionByAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.SessionId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidSessionId)
	}

	return nil
}

func validateRevokeUserSessionsReq(req *authv0.RevokeUserSessionsRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.RefreshToken == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidRefreshToken)
	}
	if req.TotpCode != nil {
		if *req.TotpCode == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidTotpCode)
		}
	}

	return nil
}

func validateRevokeUserSessionsByAdminReq(req *authv0.RevokeUserSessionsByAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}

	return nil
}

func validateGetUserActiveSessionsReq(req *authv0.GetUserActiveSessionsRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.RefreshToken == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidRefreshToken)
	}

	return nil
}

func validateGetUserActiveSessionsForAdminReq(req *authv0.GetUserActiveSessionsForAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}

	return nil
}

func validateChangePasswordReq(req *authv0.ChangePasswordRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.OldPassword == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidOldPassword)
	}
	if req.NewPassword == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidNewPassword)
	}
	if req.TotpCode != nil {
		if *req.TotpCode == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidTotpCode)
		}
	}
	if req.Browser == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidBrowser)
	}
	if req.Os == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidOs)
	}

	return nil
}

func validateRequestPasswordResetReq(req *authv0.RequestPasswordResetRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.Email == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidEmail)
	}

	return nil
}

func validateVerifyResetTokenReq(req *authv0.VerifyResetTokenRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.Token == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidResetToken)
	}

	return nil
}

func validateResetPasswordReq(req *authv0.ResetPasswordRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.Token == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidResetToken)
	}
	if req.NewPassword == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidNewPassword)
	}

	return nil
}

func validateConfirmEnableTotpReq(req *authv0.ConfirmEnableTotpRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.EnablingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidEnablingId)
	}
	if req.ConfirmationCode == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidCode)
	}
	if req.TotpCode == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidTotpCode)
	}

	return nil
}

func validateResendEnableTotpCodeReq(req *authv0.ResendEnableTotpCodeRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.EnablingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidEnablingId)
	}

	return nil
}

func validateConfirmDisableTotpReq(req *authv0.ConfirmDisableTotpRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.DisablingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidDisablingId)
	}
	if req.ConfirmationCode == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidCode)
	}
	if req.TotpCode == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidTotpCode)
	}

	return nil
}

func validateResendDisableTotpCodeReq(req *authv0.ResendDisableTotpCodeRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.DisablingId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidDisablingId)
	}

	return nil
}

func validateDisableTotpByAdminReq(req *authv0.DisableTotpByAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}

	return nil
}

func validateValidateTotpCodeReq(req *authv0.ValidateTotpCodeRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}
	if req.TotpCode != nil && *req.TotpCode == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidTotpCode)
	}

	return nil
}

func validateStartTelegramLinkReq(req *authv0.StartTelegramLinkRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.TotpCode != nil {
		if *req.TotpCode == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidTotpCode)
		}
	}

	return nil
}

func validateConfirmTelegramLinkReq(req *authv0.ConfirmTelegramLinkRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.LinkToken == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidLinkToken)
	}
	if req.TelegramUserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidTelegramUserId)
	}
	if req.TelegramChatId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidTelegramChatId)
	}

	return nil
}

func validateUnlinkTelegramByUserIdReq(req *authv0.UnlinkTelegramByUserIdRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.TotpCode != nil {
		if *req.TotpCode == "" {
			return status.Error(codes.InvalidArgument, gen.ErrInvalidTotpCode)
		}
	}

	return nil
}

func validateUnlinkTelegramByAdminReq(req *authv0.UnlinkTelegramByAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}

	return nil
}

func validateGetUserByEmailReq(req *authv0.GetUserByEmailRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.Email == "" {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidEmail)
	}

	return nil
}

func validateGetReferrerIdReq(req *authv0.GetReferrerIdRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}

	return nil
}

func validateIsAdminReq(req *authv0.IsAdminRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}

	return nil
}

func validateEnforceSessionsLimitReq(req *authv0.EnforceSessionsLimitRequest) error {
	if req == nil {
		return status.Error(codes.InvalidArgument, gen.ErrNilRequest)
	}

	if req.UserId <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidUserId)
	}
	if req.MaxSessions != nil && *req.MaxSessions <= 0 {
		return status.Error(codes.InvalidArgument, gen.ErrInvalidMaxSessions)
	}

	return nil
}

func toActiveSession(session *session.ActiveSessionView) *authv0.ActiveSessionView {
	if session == nil {
		return nil
	}

	return &authv0.ActiveSessionView{
		SessionId: session.SessionId,
		UserId:    session.UserId,
		CreatedIp: session.CreatedIp,
		LastIp:    session.LastIp,
		Browser:   session.Browser,
		Os:        session.Os,
		CreatedAt: timestamppb.New(session.CreatedAt),
		UpdatedAt: timestamppb.New(session.UpdatedAt),
		IsCurrent: session.IsCurrent,
	}
}

func toUserWithTelegramLink(user *telegram.UserWithTelegramLink) *authv0.UserWithTelegramLink {
	if user == nil {
		return nil
	}

	return &authv0.UserWithTelegramLink{
		UserId:           user.UserId,
		TelegramUserId:   user.TelegramUserId,
		TelegramChatId:   user.TelegramChatId,
		TelegramUsername: user.TelegramUsername,
	}
}

func toGetUserByEmailResponse(user *userservice.UserView) *authv0.GetUserByEmailResponse {
	if user == nil {
		return nil
	}

	return &authv0.GetUserByEmailResponse{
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
	}
}
