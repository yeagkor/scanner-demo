package session

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/yeagkor/scanner-demo/auth/config"
	"github.com/yeagkor/scanner-demo/auth/internal/client"
	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
	"github.com/yeagkor/scanner-demo/auth/pkg/jwt"
	"github.com/yeagkor/scanner-demo/internal/logger"
)

type Service struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup

	cfg *config.Config
	log *logger.Logger
	db  *sql.DB

	limiter service.FailsLimiter

	userRepo    UserRepository
	sessionRepo SessionRepository
	tokenRepo   TokenRepository

	hashWorker  HashWorker
	tokenWorker TokenWorker

	twoFaService service.TwoFaService
	userService  UserService

	subscriptionClient SubscriptionClient
}

func NewService(cfg *config.Config, log *logger.Logger, db *sql.DB, limiter service.FailsLimiter,
	userRepo UserRepository, sessionRepo SessionRepository, tokenRepo TokenRepository,
	hashWorker HashWorker, tokenWorker TokenWorker, twoFaService service.TwoFaService,
	userService UserService, subscriptionClient SubscriptionClient) *Service {
	return &Service{
		cfg:                cfg,
		log:                log,
		db:                 db,
		limiter:            limiter,
		userRepo:           userRepo,
		sessionRepo:        sessionRepo,
		tokenRepo:          tokenRepo,
		hashWorker:         hashWorker,
		tokenWorker:        tokenWorker,
		twoFaService:       twoFaService,
		userService:        userService,
		subscriptionClient: subscriptionClient,
	}
}

func (s *Service) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	s.cancel = cancel

	s.wg.Add(1)
	go s.setRevokedLoop(ctx)

	s.wg.Add(1)
	go s.deleteOldLoop(ctx)
}

func (s *Service) Stop() {
	if s.cancel != nil {
		s.cancel()
	}

	s.wg.Wait()
}

func (s *Service) Login(ctx context.Context, param *LoginParam) (*LoginResp, error) {
	const op = "service.session.Login"

	if param == nil {
		return nil, fmt.Errorf("%s: param is nil", op)
	}

	if err := service.ValidateBrowserAndOs(param.Browser, param.Os); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	isBanned, _ := s.limiter.IsBanned(param.ClientIp)
	if isBanned {
		return nil, fmt.Errorf("%s: %w", op, service.ErrBannedByIp)
	}

	email, err := service.ValidateEmail(param.Email)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			s.limiter.OnFailure(param.ClientIp)
			return nil, fmt.Errorf("%s: %w", op, service.ErrInvalidCredentials)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.hashWorker.CompareHashAndPassword(user.Passhash, param.Password); err != nil {
		s.limiter.OnFailure(param.ClientIp)
		return nil, fmt.Errorf("%s: %w", op, service.ErrInvalidCredentials)
	}

	if user.TotpEnabled {
		if param.TotpCode == nil {
			return nil, fmt.Errorf("%s: %w", op, service.ErrTotpCodeRequired)
		}
		if err := s.twoFaService.ValidateTotpCode(ctx, user.TotpSecret, *param.TotpCode); err != nil {
			s.limiter.OnFailure(param.ClientIp)
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	resp, err := s.CreateSession(ctx, tx, user, param.ClientIp, param.Browser, param.Os)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	s.limiter.OnSuccess(param.ClientIp)

	return resp, nil
}

func (s *Service) RefreshTokens(ctx context.Context, param *RefreshTokensParam) (*RefreshTokensResp, error) {
	const op = "service.session.RefreshTokens"

	if param == nil {
		return nil, fmt.Errorf("%s: param is nil", op)
	}

	if err := service.ValidateBrowserAndOs(param.Browser, param.Os); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	claims, err := s.tokenWorker.ParseRefreshToken(param.RefreshToken)
	if err != nil {
		if errors.Is(err, jwt.ErrInvalidToken) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrInvalidToken)
		}
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrTokenExpired)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	token, err := s.loadTokenAndCheckTx(ctx, tx, claims.TokenId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	user, err := s.userRepo.GetByIDTx(ctx, tx, token.UserId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return nil, service.ErrInvalidToken
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if user.UserId != claims.UserId {
		return nil, fmt.Errorf("%s: %w", op, service.ErrInvalidToken)
	}

	session, err := s.loadSessionAndCheck(ctx, tx, token.SessionId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if token.UserId != session.UserId {
		return nil, fmt.Errorf("%s: %w", op, service.ErrInvalidToken)
	}

	if err := s.tokenRepo.RevokeByIdTx(ctx, tx, claims.TokenId, entity.RevokedReasonRefreshed); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	accessToken, refreshToken, err := s.createTokens(ctx, tx, user, session.SessionId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	session.LastIp = param.ClientIp
	session.Browser = param.Browser
	session.Os = param.Os

	if err := s.sessionRepo.UpdateTx(ctx, tx, session); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &RefreshTokensResp{
		AccessToken:    accessToken,
		RefreshToken:   refreshToken,
		RevokedTokenId: claims.TokenId,
	}, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) (*int64, error) {
	const op = "service.session.Logout"

	claims, err := s.tokenWorker.ParseRefreshToken(refreshToken)
	if err != nil {
		if errors.Is(err, jwt.ErrInvalidToken) || errors.Is(err, jwt.ErrTokenExpired) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	token, err := s.tokenRepo.GetByIdTx(ctx, tx, claims.TokenId)
	if err != nil {
		if errors.Is(err, repo.ErrTokenNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.tokenRepo.RevokeByIdTx(ctx, tx, claims.TokenId, entity.RevokedReasonLogout); err != nil {
		if !errors.Is(err, repo.ErrTokenNotFound) {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	if err := s.sessionRepo.RevokeByIDTx(ctx, tx, token.SessionId, entity.RevokedReasonLogout); err != nil {
		if !errors.Is(err, repo.ErrSessionNotFound) {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &token.SessionId, nil
}

func (s *Service) RevokeSession(ctx context.Context, userId, sessionId int64, totpCode *string) (int64, error) {
	const op = "service.session.RevokeSession"

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	user, err := s.userRepo.GetByIDTx(ctx, tx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return 0, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if user.TotpEnabled {
		if totpCode == nil {
			return 0, fmt.Errorf("%s: %w", op, service.ErrTotpCodeRequired)
		}
		if err := s.twoFaService.ValidateTotpCode(ctx, user.TotpSecret, *totpCode); err != nil {
			return 0, fmt.Errorf("%s: %w", op, err)
		}
	}

	session, err := s.sessionRepo.GetByIDTx(ctx, tx, sessionId)
	if err != nil {
		if errors.Is(err, repo.ErrSessionNotFound) {
			return 0, fmt.Errorf("%s: %w", op, service.ErrSessionNotFound)
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if session.UserId != userId {
		return 0, fmt.Errorf("%s: %w", op, service.ErrSessionAccessDenied)
	}

	if session.RevokedAt != nil {
		return session.SessionId, nil
	}

	if err := s.sessionRepo.RevokeByIDTx(ctx, tx, sessionId, entity.RevokedReasonRevokedByUser); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.tokenRepo.RevokeBySessionIdTx(ctx, tx, sessionId, entity.RevokedReasonRevokedByUser); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return session.SessionId, nil
}

func (s *Service) RevokeSessionByAdmin(ctx context.Context, callerId, sessionId int64) (int64, error) {
	const op = "service.session.RevokeSessionByAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	session, err := s.sessionRepo.GetByIDTx(ctx, tx, sessionId)
	if err != nil {
		if errors.Is(err, repo.ErrSessionNotFound) {
			return 0, fmt.Errorf("%s: %w", op, service.ErrSessionNotFound)
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if session.RevokedAt != nil {
		return session.SessionId, nil
	}

	if err := s.sessionRepo.RevokeByIDTx(ctx, tx, sessionId, entity.RevokedReasonRevokedByAdmin); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.tokenRepo.RevokeBySessionIdTx(ctx, tx, sessionId, entity.RevokedReasonRevokedByAdmin); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return session.SessionId, nil
}

func (s *Service) RevokeUserSessions(ctx context.Context, userId int64, refreshToken string, revokeCurrent bool, totpCode *string) ([]int64, error) {
	const op = "service.session.RevokeUserSessions"

	claims, err := s.tokenWorker.ParseRefreshToken(refreshToken)
	if err != nil {
		if errors.Is(err, jwt.ErrInvalidToken) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrInvalidToken)
		}
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrTokenExpired)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if claims.UserId != userId {
		return nil, fmt.Errorf("%s: %w", op, service.ErrInvalidToken)
	}

	token, err := s.loadTokenAndCheck(ctx, claims.TokenId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	user, err := s.userRepo.GetByIDTx(ctx, tx, userId)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if user.TotpEnabled {
		if totpCode == nil {
			return nil, fmt.Errorf("%s: %w", op, service.ErrTotpCodeRequired)
		}
		if err := s.twoFaService.ValidateTotpCode(ctx, user.TotpSecret, *totpCode); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}
	}

	var revokedIds []int64
	if revokeCurrent {
		revokedIds, err = s.sessionRepo.RevokeByUserIDTx(ctx, tx, userId, entity.RevokedReasonRevokedByUser)
	} else {
		revokedIds, err = s.sessionRepo.RevokeByUserIdWithoutTx(ctx, tx, userId, token.SessionId, entity.RevokedReasonRevokedByUser)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.tokenRepo.RevokeBySessionIdsTx(ctx, tx, revokedIds, entity.RevokedReasonRevokedByUser); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return revokedIds, nil
}

func (s *Service) RevokeUserSessionsByAdmin(ctx context.Context, callerId, userId int64) ([]int64, error) {
	const op = "service.session.RevokeUserSessionsByAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	revokedIds, err := s.sessionRepo.RevokeByUserIDTx(ctx, tx, userId, entity.RevokedReasonRevokedByAdmin)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := s.tokenRepo.RevokeBySessionIdsTx(ctx, tx, revokedIds, entity.RevokedReasonRevokedByAdmin); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return revokedIds, nil
}

func (s *Service) GetUserActiveSessions(ctx context.Context, userId int64, refreshToken string) ([]ActiveSessionView, error) {
	const op = "service.session.GetUserActiveSessions"

	claims, err := s.tokenWorker.ParseRefreshToken(refreshToken)
	if err != nil {
		if errors.Is(err, jwt.ErrInvalidToken) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrInvalidToken)
		}
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, fmt.Errorf("%s: %w", op, service.ErrTokenExpired)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if claims.UserId != userId {
		return nil, fmt.Errorf("%s: %w", op, service.ErrInvalidToken)
	}

	token, err := s.loadTokenAndCheck(ctx, claims.TokenId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	sessions, err := s.sessionRepo.GetUserActiveSessions(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	for i := range sessions {
		if sessions[i].SessionId == token.SessionId {
			sessions[i].IsCurrent = true
		}
	}

	return sessions, nil
}

func (s *Service) GetUserActiveSessionsForAdmin(ctx context.Context, callerId, userId int64) ([]ActiveSessionView, error) {
	const op = "service.session.GetUserActiveSessionsForAdmin"

	if err := s.checkIsAdmin(ctx, callerId); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	sessions, err := s.sessionRepo.GetUserActiveSessions(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sessions, nil
}

func (s *Service) CreateSession(ctx context.Context, tx *sql.Tx, user *entity.User, clientIp, browser, os string) (*LoginResp, error) {
	maxSessions, err := s.getUserActiveSessionsLimit(ctx, user.UserId)
	if err != nil {
		return nil, err
	}

	if err := s.userRepo.LockUserForOpsTx(ctx, tx, user.UserId); err != nil {
		return nil, err
	}

	sessionsCount, err := s.sessionRepo.CountActiveByUserIdTx(ctx, tx, user.UserId)
	if err != nil {
		return nil, err
	}

	var revokedSessionIds []int64

	if sessionsCount >= maxSessions {
		limit := 1 + sessionsCount - maxSessions
		revokedSessionIds, err = s.revokeOldestUserSessions(ctx, tx, user.UserId, limit)
		if err != nil {
			return nil, err
		}
	}

	sessionId, err := s.sessionRepo.CreateTx(ctx, tx, &repo.CreateSessionParam{
		UserId:   user.UserId,
		ClientIp: clientIp,
		Browser:  browser,
		Os:       os,
	})
	if err != nil {
		return nil, err
	}

	accessToken, refreshToken, err := s.createTokens(ctx, tx, user, sessionId)
	if err != nil {
		return nil, err
	}

	return &LoginResp{
		AccessToken:       accessToken,
		RefreshToken:      refreshToken,
		RevokedSessionIds: revokedSessionIds,
	}, nil
}

func (s *Service) OnPasswordChanged(ctx context.Context, tx *sql.Tx, userId int64) ([]int64, error) {
	if err := s.tokenRepo.RevokeByUserIdTx(ctx, tx, userId, entity.RevokedReasonPasswordChanged); err != nil {
		return nil, err
	}

	return s.sessionRepo.RevokeByUserIDTx(ctx, tx, userId, entity.RevokedReasonPasswordChanged)
}

func (s *Service) EnforceSessionsLimit(ctx context.Context, userId int64, maxSessionsReq *int) ([]int64, error) {
	const op = "service.session.EnforceSessionsLimit"

	maxSessions := s.cfg.MaxActiveSessions
	if maxSessionsReq != nil {
		maxSessions = *maxSessionsReq
	}

	if maxSessions <= 0 {
		return nil, fmt.Errorf("%s: maxSessions must be > 0", op)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer tx.Rollback()

	if err := s.userRepo.LockUserForOpsTx(ctx, tx, userId); err != nil {
		return nil, err
	}

	sessionsCount, err := s.sessionRepo.CountActiveByUserIdTx(ctx, tx, userId)
	if err != nil {
		return nil, err
	}

	var revokedSessionIds []int64

	if sessionsCount > maxSessions {
		limit := sessionsCount - maxSessions
		revokedSessionIds, err = s.revokeOldestUserSessions(ctx, tx, userId, limit)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return revokedSessionIds, nil
}

func (s *Service) createTokens(ctx context.Context, tx *sql.Tx, user *entity.User, sessionId int64) (string, string, error) {
	tokenExpiresAt := time.Now().UTC().Add(s.cfg.RefreshTokenTTL)

	tokenId, err := s.tokenRepo.CreateTx(ctx, tx, &repo.CreateRefreshTokenParam{
		SessionId: sessionId,
		UserId:    user.UserId,
		ExpiresAt: tokenExpiresAt,
	})
	if err != nil {
		return "", "", err
	}

	accessToken, err := s.tokenWorker.GenerateAccessToken(user, tokenId, sessionId)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := s.tokenWorker.GenerateRefreshToken(user, tokenId)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *Service) loadTokenAndCheck(ctx context.Context, tokenId int64) (*entity.RefreshToken, error) {
	token, err := s.tokenRepo.GetById(ctx, tokenId)
	if err != nil {
		if errors.Is(err, repo.ErrTokenNotFound) {
			return nil, service.ErrTokenNotFound
		}
		return nil, err
	}

	if err = checkToken(token); err != nil {
		return nil, err
	}

	return token, nil
}

func (s *Service) loadTokenAndCheckTx(ctx context.Context, tx *sql.Tx, tokenId int64) (*entity.RefreshToken, error) {
	token, err := s.tokenRepo.GetByIdTx(ctx, tx, tokenId)
	if err != nil {
		if errors.Is(err, repo.ErrTokenNotFound) {
			return nil, service.ErrTokenNotFound
		}
		return nil, err
	}

	if err = checkToken(token); err != nil {
		return nil, err
	}

	return token, nil
}

func (s *Service) loadSessionAndCheck(ctx context.Context, tx *sql.Tx, sessionId int64) (*entity.Session, error) {
	session, err := s.sessionRepo.GetByIDTx(ctx, tx, sessionId)
	if err != nil {
		if errors.Is(err, repo.ErrSessionNotFound) {
			return nil, service.ErrInvalidToken
		}
		return nil, err
	}

	if session.RevokedAt != nil {
		if session.RevokedReason != nil {
			return nil, revokedReasonToError(*session.RevokedReason)
		}
		return nil, service.ErrTokenRevoked
	}

	return session, nil
}

func (s *Service) revokeOldestUserSessions(ctx context.Context, tx *sql.Tx, userId int64, limit int) ([]int64, error) {
	sessionIds, err := s.sessionRepo.RevokeOldestSessionsByUserIdTx(ctx, tx, userId, limit, entity.RevokedReasonSessionsLimit)
	if err != nil {
		return nil, err
	}

	if err := s.tokenRepo.RevokeBySessionIdsTx(ctx, tx, sessionIds, entity.RevokedReasonSessionsLimit); err != nil {
		return nil, err
	}

	return sessionIds, nil
}

func (s *Service) getUserActiveSessionsLimit(ctx context.Context, userId int64) (int, error) {
	info, err := s.subscriptionClient.GetUserActiveSubscriptionInfo(ctx, userId)
	if err != nil {
		if errors.Is(err, client.ErrActiveSubscriptionNotFound) {
			return s.cfg.MaxActiveSessions, nil
		}
		return 0, err
	}

	limits, err := toMap(info.Limits)
	if err != nil {
		return 0, err
	}

	maxSessionsRaw, exists := limits[s.cfg.Limits.MaxSessionsLimitName]
	if !exists {
		return s.cfg.MaxActiveSessions, nil
	}

	var maxSessions int
	switch v := maxSessionsRaw.(type) {
	case int:
		maxSessions = v
	case int64:
		maxSessions = int(v)
	case float64:
		maxSessions = int(v)
	default:
		return s.cfg.MaxActiveSessions, nil
	}

	return maxSessions, nil
}

func (s *Service) checkIsAdmin(ctx context.Context, userId int64) error {
	isAdmin, err := s.userService.IsAdmin(ctx, userId)
	if err != nil {
		return err
	}
	if !isAdmin {
		return service.ErrNotAdmin
	}

	return nil
}

func (s *Service) setRevokedLoop(ctx context.Context) {
	const op = "service.session.setRevokedLoop"

	defer s.wg.Done()

	s.setRevoked(ctx)

	ticker := time.NewTicker(SetRevokedInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.setRevoked(ctx)
		}
	}
}

func (s *Service) deleteOldLoop(ctx context.Context) {
	const op = "service.session.deleteOldLoop"

	defer s.wg.Done()

	s.deleteOld(ctx)

	ticker := time.NewTicker(DeleteOldInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.deleteOld(ctx)
		}
	}
}

func (s *Service) setRevoked(ctx context.Context) {
	const op = "service.session.setRevoked"

	revokedIds, err := s.tokenRepo.SetRevoked(ctx)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to revoked tokens: %v", op, err))
		return
	}

	if len(revokedIds) == 0 {
		return
	}

	revokedCount, err := s.sessionRepo.SetRevoked(ctx, revokedIds)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to revoked sessions: %v", op, err))
		return
	}

	s.log.Info(fmt.Sprintf("%s: revoked %d sessions", op, revokedCount))
}

func (s *Service) deleteOld(ctx context.Context) {
	const op = "service.session.deleteOld"

	tokensCount, err := s.tokenRepo.DeleteOldAndRevoked(ctx, RefreshTokenMaxAge)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to delete old tokens: %v", op, err))
		return
	}

	sessionsCount, err := s.sessionRepo.DeleteOldAndRevoked(ctx, SessionMaxAge)
	if err != nil {
		s.log.Error(fmt.Sprintf("%s: failed to delete old sessions: %v", op, err))
		return
	}

	if tokensCount > 0 || sessionsCount > 0 {
		s.log.Info(fmt.Sprintf("%s: deleted %d tokens and %d sessions", op, tokensCount, sessionsCount))
	}
}
