package registration

import (
	"context"
	"database/sql"
	"fmt"
	"net/mail"
	"strings"

	"github.com/yeagkor/scanner-demo/auth/internal/entity"
	"github.com/yeagkor/scanner-demo/auth/internal/repo"
	"github.com/yeagkor/scanner-demo/auth/internal/service"
	"github.com/yeagkor/scanner-demo/auth/pkg/email"
)

type UserRepository interface {
	Create(ctx context.Context, param *repo.CreateUserParam) (int64, error)
	CreateTx(ctx context.Context, tx *sql.Tx, param *repo.CreateUserParam) (int64, error)
	IsEmailExists(ctx context.Context, email string) (bool, error)
}

type PendingRepository interface {
	Create(ctx context.Context, param *repo.CreateRegistrationParam) (int64, error)
	GetByID(ctx context.Context, registrationId int64) (*entity.PendingRegistration, error)
	GetByIDTx(ctx context.Context, tx *sql.Tx, registrationId int64) (*entity.PendingRegistration, error)
	Update(ctx context.Context, pr *entity.PendingRegistration) error
	UpdateTx(ctx context.Context, tx *sql.Tx, pr *entity.PendingRegistration) error
}

type HashWorker interface {
	MakeHash(password string) ([]byte, error)
}

type EmailWorker interface {
	SendConfirmationCode(ctx context.Context, email, code string, purpose email.CodePurpose) error
}

type ReferralClient interface {
	GetReferrerIdByToken(ctx context.Context, referralToken string) (int64, error)
}

type ReferralClaimOutbox interface {
	CreateOutboxTx(ctx context.Context, tx *sql.Tx, userId int64, referralToken string) error
}

type StartRegistrationParam struct {
	ClientIp      string
	Email         string
	Password      string
	ReferralToken *string
}

type ConfirmRegistrationParam struct {
	ClientIp         string
	RegistrationId   int64
	ConfirmationCode string
}

func validateEmail(email string) (string, error) {
	if strings.Contains(email, " ") {
		return "", fmt.Errorf("%w: email must not contain spaces", service.ErrInvalidEmail)
	}

	email = strings.ToLower(email)

	if len(email) > service.MaxEmailLength {
		return "", fmt.Errorf("%w: email must be max %d characters", service.ErrInvalidEmail, service.MaxEmailLength)
	}

	parsed, err := mail.ParseAddress(email)
	if err != nil {
		return "", fmt.Errorf("%w: failed to parse email: %w", service.ErrInvalidEmail, err)
	}

	parts := strings.Split(parsed.Address, "@")
	if len(parts) != 2 {
		return "", service.ErrInvalidEmail
	}

	local, domain := parts[0], parts[1]

	if local == "" {
		return "", fmt.Errorf("%w: local part must contain min 1 letter", service.ErrInvalidEmail)
	}
	if len(local) > service.MaxLocalLength {
		return "", fmt.Errorf("%w: local part must be max %d characters", service.ErrInvalidEmail, service.MaxLocalLength)
	}

	if domain == "" {
		return "", fmt.Errorf("%w: domain must contain min 1 letter", service.ErrInvalidEmail)
	}
	if len(domain) > service.MaxDomainLength {
		return "", fmt.Errorf("%w: domain part must be max %d characters", service.ErrInvalidEmail, service.MaxDomainLength)
	}
	if !strings.Contains(domain, ".") {
		return "", fmt.Errorf("%w: domain must contain min 1 dot", service.ErrInvalidEmail)
	}

	return email, nil
}

func mapPendingResultToError(result service.PendingCheckResult) error {
	return service.ErrRegistrationCancelledExpired
}

func mapCodeResultToError(result service.CodeCheckResult) error {
	return service.ErrInvalidConfirmationCode
}
