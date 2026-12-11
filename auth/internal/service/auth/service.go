package auth

import (
	"context"

	"github.com/yeagkor/scanner-demo/auth/internal/service/credentials"
	"github.com/yeagkor/scanner-demo/auth/internal/service/registration"
	"github.com/yeagkor/scanner-demo/auth/internal/service/session"
	"github.com/yeagkor/scanner-demo/auth/internal/service/telegram"
	"github.com/yeagkor/scanner-demo/auth/internal/service/twofa"
	"github.com/yeagkor/scanner-demo/auth/internal/service/user"
)

type Service struct {
	registrationService *registration.Service
	sessionService      *session.Service
	credentialsService  *credentials.Service
	userService         *user.Service
	twoFaService        *twofa.Service
	telegramService     *telegram.Service
}

func NewService(registrationService *registration.Service,
	sessionService *session.Service, credentialsService *credentials.Service,
	userService *user.Service, twoFaService *twofa.Service, telegramService *telegram.Service) *Service {

	return &Service{
		registrationService: registrationService,
		sessionService:      sessionService,
		credentialsService:  credentialsService,
		userService:         userService,
		twoFaService:        twoFaService,
		telegramService:     telegramService,
	}
}
func (s *Service) StartRegistration(ctx context.Context, param *registration.StartRegistrationParam) (int64, error) {
	return s.registrationService.StartRegistration(ctx, param)
}

func (s *Service) ConfirmRegistration(ctx context.Context, param *registration.ConfirmRegistrationParam) (int64, error) {
	return s.registrationService.ConfirmRegistration(ctx, param)
}

func (s *Service) ResendEmailConfirmation(ctx context.Context, registrationId int64, clientIp string) error {
	return s.registrationService.ResendEmailConfirmation(ctx, registrationId, clientIp)
}

func (s *Service) Login(ctx context.Context, param *session.LoginParam) (*session.LoginResp, error) {
	return s.sessionService.Login(ctx, param)
}

func (s *Service) RefreshTokens(ctx context.Context, param *session.RefreshTokensParam) (*session.RefreshTokensResp, error) {
	return s.sessionService.RefreshTokens(ctx, param)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) (*int64, error) {
	return s.sessionService.Logout(ctx, refreshToken)
}

func (s *Service) RevokeSession(ctx context.Context, userId, sessionId int64, totpCode *string) (int64, error) {
	return s.sessionService.RevokeSession(ctx, userId, sessionId, totpCode)
}

func (s *Service) RevokeSessionByAdmin(ctx context.Context, callerId, sessionId int64) (int64, error) {
	return s.sessionService.RevokeSessionByAdmin(ctx, callerId, sessionId)
}

func (s *Service) RevokeUserSessions(ctx context.Context, userId int64, refreshToken string, revokeCurrent bool, totpCode *string) ([]int64, error) {
	return s.sessionService.RevokeUserSessions(ctx, userId, refreshToken, revokeCurrent, totpCode)
}

func (s *Service) RevokeUserSessionsByAdmin(ctx context.Context, callerId, userId int64) ([]int64, error) {
	return s.sessionService.RevokeUserSessionsByAdmin(ctx, callerId, userId)
}

func (s *Service) GetUserActiveSessions(ctx context.Context, userId int64, refreshToken string) ([]session.ActiveSessionView, error) {
	return s.sessionService.GetUserActiveSessions(ctx, userId, refreshToken)
}

func (s *Service) GetUserActiveSessionsForAdmin(ctx context.Context, callerId, userId int64) ([]session.ActiveSessionView, error) {
	return s.sessionService.GetUserActiveSessionsForAdmin(ctx, callerId, userId)
}

func (s *Service) EnforceSessionsLimit(ctx context.Context, userId int64, maxSessionsReq *int) ([]int64, error) {
	return s.sessionService.EnforceSessionsLimit(ctx, userId, maxSessionsReq)
}

func (s *Service) ChangePassword(ctx context.Context, param *credentials.ChangePasswordParam) (*credentials.ChangePasswordResp, error) {
	return s.credentialsService.ChangePassword(ctx, param)
}

func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	return s.credentialsService.RequestPasswordReset(ctx, email)
}

func (s *Service) VerifyResetToken(ctx context.Context, token string) error {
	return s.credentialsService.VerifyResetToken(ctx, token)
}

func (s *Service) ResetPassword(ctx context.Context, token string, newPassword string) ([]int64, error) {
	return s.credentialsService.ResetPassword(ctx, token, newPassword)
}

func (s *Service) StartEnableTotp(ctx context.Context, userId int64) (*twofa.StartEnableTotpResp, error) {
	return s.twoFaService.StartEnableTotp(ctx, userId)
}

func (s *Service) ConfirmEnableTotp(ctx context.Context, param *twofa.ConfirmEnableTotpParam) error {
	return s.twoFaService.ConfirmEnableTotp(ctx, param)
}

func (s *Service) ResendEnableTotpCode(ctx context.Context, userId, enablingId int64) error {
	return s.twoFaService.ResendEnableTotpCode(ctx, userId, enablingId)
}

func (s *Service) StartDisableTotp(ctx context.Context, userId int64) (int64, error) {
	return s.twoFaService.StartDisableTotp(ctx, userId)
}

func (s *Service) ConfirmDisableTotp(ctx context.Context, param *twofa.ConfirmDisableTotpParam) error {
	return s.twoFaService.ConfirmDisableTotp(ctx, param)
}

func (s *Service) ResendDisableTotpCode(ctx context.Context, userId, disablingId int64) error {
	return s.twoFaService.ResendDisableTotpCode(ctx, userId, disablingId)
}

func (s *Service) DisableTotpByAdmin(ctx context.Context, callerId, userId int64) error {
	return s.twoFaService.DisableTotpByAdmin(ctx, callerId, userId)
}

func (s *Service) ValidateTotpCodeForUser(ctx context.Context, userId int64, totpCode *string) error {
	return s.twoFaService.ValidateTotpCodeForUser(ctx, userId, totpCode)
}

func (s *Service) StartTelegramLink(ctx context.Context, userId int64, totpCode *string) (string, error) {
	return s.telegramService.StartTelegramLink(ctx, userId, totpCode)
}

func (s *Service) ConfirmTelegramLink(ctx context.Context, param *telegram.ConfirmTelegramLinkParam) error {
	return s.telegramService.ConfirmTelegramLink(ctx, param)
}

func (s *Service) UnlinkTelegramByUserId(ctx context.Context, userId int64, totpCode *string) error {
	return s.telegramService.UnlinkTelegramByUserId(ctx, userId, totpCode)
}

func (s *Service) UnlinkTelegramByTelegramUserId(ctx context.Context, telegramUserId int64) error {
	return s.telegramService.UnlinkTelegramByTelegramUserId(ctx, telegramUserId)
}

func (s *Service) UnlinkTelegramByAdmin(ctx context.Context, callerId, userId int64) error {
	return s.telegramService.UnlinkTelegramByAdmin(ctx, callerId, userId)
}

func (s *Service) GetTelegramLinked(ctx context.Context) ([]*telegram.UserWithTelegramLink, error) {
	return s.telegramService.GetTelegramLinked(ctx)
}

func (s *Service) OnTelegramUsernamesUpdated(ctx context.Context, users []*telegram.UserWithTelegramLink) error {
	return s.telegramService.OnUsernamesUpdated(ctx, users)
}

func (s *Service) GetUserById(ctx context.Context, userId int64) (*user.UserView, error) {
	return s.userService.GetById(ctx, userId)
}

func (s *Service) GetUserByEmailForAdmin(ctx context.Context, email string, calledId int64) (*user.UserView, error) {
	return s.userService.GetByEmailForAdmin(ctx, email, calledId)
}

func (s *Service) GetUserByEmail(ctx context.Context, email string) (*user.UserView, error) {
	return s.userService.GetByEmail(ctx, email)
}

func (s *Service) GetReferrerId(ctx context.Context, userId int64) (*int64, error) {
	return s.userService.GetReferrerId(ctx, userId)
}

func (s *Service) GetUserReferralsCount(ctx context.Context, userId int64) (int32, error) {
	return s.userService.GetUserReferralsCount(ctx, userId)
}

func (s *Service) GetUsersCountForAdmin(ctx context.Context, callerId int64) (int64, error) {
	return s.userService.GetUsersCountForAdmin(ctx, callerId)
}

func (s *Service) IsAdmin(ctx context.Context, userId int64) (bool, error) {
	return s.userService.IsAdmin(ctx, userId)
}
